package membership

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	"github.com/krackl1n/careeria/services/company/internal/domain/access"
	"github.com/krackl1n/careeria/services/company/internal/domain/event"
	"github.com/krackl1n/careeria/services/company/internal/domain/invitation"
	"github.com/krackl1n/careeria/services/company/internal/usecase/apperr"
)

func (s *Service) RevokeInvitation(
	ctx context.Context,
	actorID, companyID, invitationID uuid.UUID,
	expectedCompany, expectedInvitation int64,
) (*invitation.Invitation, int64, error) {
	if actorID == uuid.Nil {
		return nil, 0, apperr.New(apperr.Unauthorized, "company_identity_required", "trusted identity is required", nil)
	}

	grant, err := s.authorizer.Authorize(ctx, actorID, companyID, access.RevokeInvitation)
	if err != nil {
		return nil, 0, apperr.Authorization("authorize RevokeInvitation", err)
	}

	var result *invitation.Invitation
	var version int64
	err = s.transactions.Do(ctx, func(tx context.Context) error {
		current, err := s.companies.Lock(tx, companyID)
		if err != nil {
			return apperr.Persistence("lock company", err)
		}
		if err := current.ExpectVersion(expectedCompany); err != nil {
			return apperr.Domain("check company version", err)
		}
		actor, err := s.members.GetByIdentity(tx, companyID, actorID)
		if err != nil && !errors.Is(err, domain.ErrNotFound) {
			return apperr.Persistence("read local actor membership", err)
		}
		if err := grant.RequireMember(current, actor, actorID); err != nil {
			return apperr.Domain("check current company access", err)
		}
		entity, err := s.invitations.Lock(tx, companyID, invitationID)
		if err != nil {
			return apperr.Persistence("lock invitation", err)
		}
		if err := entity.ExpectVersion(expectedInvitation); err != nil {
			return apperr.Domain("check invitation version", err)
		}
		now := s.clock.Now().UTC()
		if err := entity.Revoke(now); err != nil {
			return apperr.Domain("revoke invitation", err)
		}
		version, err = s.companies.AdvanceVersion(tx, companyID, expectedCompany, now)
		if err != nil {
			return apperr.Persistence("advance company guard", err)
		}
		if err := s.invitations.Update(tx, entity, expectedInvitation); err != nil {
			return apperr.Persistence("save revoked invitation", err)
		}
		if err := s.audit.Create(tx, s.ids.New(), companyID, actorID, entity.ID, "InvitationRevoked", "", now); err != nil {
			return apperr.Persistence("save InvitationRevoked audit", err)
		}
		{
			payload, err := s.encoder.Encode(event.InvitationClosed{SchemaVersion: 1, CompanyID: companyID, InvitationID: entity.ID, Status: entity.Status})
			if err != nil {
				return apperr.New(
					apperr.Internal,
					"company_event_encoding_failed",
					"could not encode company event",
					fmt.Errorf("encode InvitationClosed: %w", err),
				)
			}
			if err := s.outbox.Create(
				tx,
				s.ids.New(),
				s.ids.New(),
				entity.ID,
				"Invitation",
				"InvitationClosed",
				entity.Version,
				payload,
				now,
			); err != nil {
				return apperr.Persistence("save InvitationClosed event", err)
			}
		}
		result = entity
		return nil
	})
	if err != nil {
		return nil, 0, apperr.Persistence("revoke invitation transaction", err)
	}

	return result, version, nil
}
