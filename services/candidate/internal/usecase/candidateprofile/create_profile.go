package candidateprofile

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumepreference"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"
)

func (s *Service) CreateProfile(ctx context.Context, actorID uuid.UUID, requestID uuid.UUID, details profile.Presentation) (*profile.Profile, error) {
	if actorID == uuid.Nil {
		return nil, apperr.Wrap("candidateprofile.CreateProfile", domain.ErrUnauthenticated)
	}

	if requestID == uuid.Nil {
		return nil, apperr.Wrap("candidateprofile.CreateProfile", domain.ErrInvalid)
	}

	hash, err := s.deps.Fingerprints.Profile(actorID, details)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.CreateProfile", err)
	}

	if p, stored, err := s.deps.Creations.Profile(ctx, requestID); err == nil {
		if err := p.ConfirmCreation(actorID, stored, hash); err != nil {
			return nil, err
		}
		return p, nil
	} else if !errors.Is(err, domain.ErrNotFound) {
		return nil, apperr.Wrap("candidateprofile.CreateProfile", err)
	}

	now := s.deps.Clock.Now().UTC().Truncate(time.Microsecond)
	p, err := profile.New(s.deps.IDs.New(), actorID, details, now)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.CreateProfile", err)
	}

	id := p.ID
	skills, err := skillset.New(id, now)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.CreateProfile", err)
	}

	prefs, err := preferences.New(id, now)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.CreateProfile", err)
	}

	resumePrefs, err := resumepreference.New(id, now)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.CreateProfile", err)
	}

	err = s.deps.Transactions.Do(ctx, func(txCtx context.Context) error {
		if err := s.deps.Profiles.Create(txCtx, p, requestID, hash); err != nil {
			return err
		}

		if err := s.deps.Skills.Create(txCtx, skills); err != nil {
			return err
		}

		if err := s.deps.Preferences.Create(txCtx, prefs); err != nil {
			return err
		}

		if err := s.deps.ResumePreferences.Create(txCtx, resumePrefs); err != nil {
			return err
		}

		return s.deps.Events.Publish(txCtx, "CandidateProfileCreated", id, 1)
	})
	if errors.Is(err, domain.ErrConflict) || errors.Is(err, domain.ErrAlreadyExists) {
		if p, stored, lookup := s.deps.Creations.Profile(ctx, requestID); lookup == nil {
			if err := p.ConfirmCreation(actorID, stored, hash); err != nil {
				return nil, err
			}
			return p, nil
		} else if !errors.Is(lookup, domain.ErrNotFound) {
			return nil, apperr.Wrap("candidateprofile.CreateProfile", lookup)
		}
	}

	if err != nil {
		return nil, apperr.Wrap("candidateprofile.CreateProfile", err)
	}

	return p, nil
}
