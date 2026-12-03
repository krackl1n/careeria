package candidateprofile

import (
	"context"
	"errors"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumepreference"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
	events "github.com/krackl1n/careeria/services/candidate/internal/event"
	"github.com/krackl1n/careeria/services/candidate/internal/requesthash"
)

func (s *Service) CreateProfile(ctx context.Context, in dto.CreateProfile) (*profile.Profile, error) {
	if in.ActorID == uuid.Nil {
		return nil, domain.ErrUnauthenticated
	}

	if in.RequestID == uuid.Nil {
		return nil, domain.ErrInvalid
	}

	hash, err := requesthash.Hash(struct {
		Actor   uuid.UUID
		Details profile.Presentation
	}{in.ActorID, in.Details})
	if err != nil {
		return nil, err
	}

	if p, stored, err := s.deps.Profiles.GetByCreateRequest(ctx, in.RequestID); err == nil {
		return s.createdProfile(p, in.ActorID, stored, hash)
	} else if !errors.Is(err, domain.ErrNotFound) {
		return nil, err
	}

	now := s.now()
	p, err := profile.New(s.deps.IDs.New(), in.ActorID, in.Details, now)
	if err != nil {
		return nil, err
	}

	id := p.ID
	skills, err := skillset.New(id, now)
	if err != nil {
		return nil, err
	}

	prefs, err := preferences.New(id, now)
	if err != nil {
		return nil, err
	}

	resumePrefs, err := resumepreference.New(id, now)
	if err != nil {
		return nil, err
	}

	err = s.deps.Transactions.Do(ctx, func(txCtx context.Context) error {
		if err := s.deps.Profiles.Create(txCtx, p, in.RequestID, hash); err != nil {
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

		return s.recordEvent(txCtx, events.NewCandidateProfileCreated, id, 1)
	})
	if errors.Is(err, domain.ErrConflict) {
		if p, stored, lookup := s.deps.Profiles.GetByCreateRequest(ctx, in.RequestID); lookup == nil {
			return s.createdProfile(p, in.ActorID, stored, hash)
		} else if !errors.Is(lookup, domain.ErrNotFound) {
			return nil, lookup
		}
	}

	if err != nil {
		return nil, err
	}

	return p, nil
}
