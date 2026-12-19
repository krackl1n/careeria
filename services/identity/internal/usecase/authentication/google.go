package authentication

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/identity/internal/domain/apperr"
	auth "github.com/krackl1n/careeria/services/identity/internal/domain/authentication"
	flow "github.com/krackl1n/careeria/services/identity/internal/domain/authenticationflow"
	transaction "github.com/krackl1n/careeria/services/identity/internal/domain/authorizationtransaction"
	identity "github.com/krackl1n/careeria/services/identity/internal/domain/identity"
	profile "github.com/krackl1n/careeria/services/identity/internal/domain/identityprofile"
)

type GoogleVerifier interface {
	Verify(context.Context, string, string) (subject, given, family string, err error)
}
type ExternalDirectory interface {
	GetByExternalSubject(context.Context, identity.ExternalProvider, identity.ExternalSubject) (*identity.Identity, error)
}

func (s *Service) EnableGoogle(verifier GoogleVerifier, directory ExternalDirectory) {
	s.google = verifier
	s.external = directory
}
func (s *Service) GoogleEnabled() bool { return s.google != nil && s.external != nil }

func (s *Service) AuthenticateWithGoogle(ctx context.Context, id uuid.UUID, credential string) (*transaction.AuthorizationTransaction, error) {
	if !s.GoogleEnabled() || id == uuid.Nil {
		return nil, invalidCredentials(nil)
	}
	sub, given, family, err := s.google.Verify(ctx, credential, id.String())
	if err != nil {
		return nil, invalidCredentials(err)
	}
	subject, err := identity.NewExternalSubject(sub)
	if err != nil || string(subject) != sub {
		return nil, invalidCredentials(err)
	}
	const provider identity.ExternalProvider = "google"
	var result *transaction.AuthorizationTransaction
	err = s.tx.Do(ctx, func(tx context.Context) error {
		t, err := s.authorizationTransactions.Get(tx, transaction.ID(id))
		if err != nil {
			return err
		}
		now := s.clock.Now()
		// Never merge an external account with an existing user by email.
		account, err := s.external.GetByExternalSubject(tx, provider, subject)
		if errors.Is(err, identity.ErrNotFound) {
			account, err = identity.NewWithExternalAccount(identity.ID(s.ids.New()), identity.ExternalAccountID(s.ids.New()), provider, subject, now)
			if err != nil {
				return err
			}
			if err = account.Activate(now); err != nil {
				return err
			}
			p, err := profile.New(account.ID, family, given, nil, now)
			if err != nil {
				return apperr.New(apperr.TypeInvalidArgument, "google_name_required", "Google account must have a first and last name", err)
			}
			if err = s.identities.Create(tx, account); err != nil {
				return err
			}
			if err = s.identityProfiles.Create(tx, p); err != nil {
				return err
			}
			event, err := s.events.Create(profile.EventTypeUpdated, profile.AggregateType, profile.AggregateID(p.IdentityID.UUID()), &p.Version, p.UpdatedEvent(), p.UpdatedAt)
			if err != nil {
				return err
			}
			if err = s.outbox.Create(tx, event); err != nil {
				return err
			}
		} else if err != nil {
			return err
		} else {
			var externalID identity.ExternalAccountID
			for _, link := range account.ExternalAccounts {
				if link.Matches(provider, subject) && link.IsUsable() {
					externalID = link.ID
					break
				}
			}
			if !externalID.IsValid() || account.Status != identity.StatusActive {
				return invalidCredentials(nil)
			}
			if err = account.RecordExternalAuthentication(externalID, now); err != nil {
				return invalidCredentials(err)
			}
			if err = s.identities.Update(tx, account); err != nil {
				return err
			}
		}
		decision, err := s.resolveNextStep(tx, t, account.ID, flow.Requirements{}, now)
		if err != nil {
			return err
		}
		if err = t.CompletePrimaryAuthentication(account.ID, auth.MethodGoogle, decision.NextStep, now); err != nil {
			return invalidCredentials(err)
		}
		if err = s.authorizationTransactions.Update(tx, t); err != nil {
			return err
		}
		result = t
		return nil
	})
	return result, err
}
