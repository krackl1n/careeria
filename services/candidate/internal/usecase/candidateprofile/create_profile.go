package candidateprofile

import (
	"context"
	"errors"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumepreference"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"
	"github.com/krackl1n/careeria/services/candidate/internal/usecase/support"
)

func (s *Service) CreateProfile(ctx context.Context, in command.CreateProfile) (*profile.Profile, error) {
	if in.ActorID == uuid.Nil {
		return nil, domain.ErrUnauthenticated
	}
	if in.RequestID == uuid.Nil || len(in.Details.Links) > s.limits.ProfileLinks {
		return nil, domain.ErrInvalid
	}
	hash, err := support.Hash(struct {
		Actor   uuid.UUID
		Details profile.Details
	}{in.ActorID, in.Details})
	if err != nil {
		return nil, err
	}
	if p, stored, err := s.deps.Core.Profiles.GetByCreateRequest(ctx, in.RequestID); err == nil {
		return s.createdProfile(p, in.ActorID, stored, hash)
	} else if !errors.Is(err, domain.ErrNotFound) {
		return nil, err
	}
	now := s.deps.Core.Now()
	p, err := profile.New(s.deps.Core.IDs.New(), in.ActorID, in.Details, now)
	if err != nil {
		return nil, err
	}
	id := p.Snapshot().ID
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
	err = s.deps.Core.Transactions.Do(ctx, func(tx context.Context) error {
		if err := s.deps.Core.Profiles.Create(tx, p, in.RequestID, hash); err != nil {
			return err
		}
		if err := s.deps.Skills.Create(tx, skills); err != nil {
			return err
		}
		if err := s.deps.Preferences.Create(tx, prefs); err != nil {
			return err
		}
		if err := s.deps.ResumePreferences.Create(tx, resumePrefs); err != nil {
			return err
		}
		return s.deps.Core.Event(tx, "CandidateProfileCreated", "CandidateProfile", id, 1)
	})
	if errors.Is(err, domain.ErrConflict) {
		if p, stored, lookup := s.deps.Core.Profiles.GetByCreateRequest(ctx, in.RequestID); lookup == nil {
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
