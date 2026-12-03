package candidateprofile

import (
	"context"
	"errors"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
	"github.com/krackl1n/careeria/services/candidate/internal/usecase/support"
)

func (s *Service) AddExperience(ctx context.Context, in command.AddExperience) (command.ExperienceResult, error) {
	if in.RequestID == uuid.Nil {
		return command.ExperienceResult{}, domain.ErrInvalid
	}
	owner, err := s.deps.Core.OwnedProfile(ctx, in.ActorID, in.CandidateID)
	if err != nil {
		return command.ExperienceResult{}, err
	}
	hash, err := support.Hash(struct {
		Actor, Candidate uuid.UUID
		Details          experience.Details
	}{in.ActorID, in.CandidateID, in.Details})
	if err != nil {
		return command.ExperienceResult{}, err
	}
	if entity, stored, err := s.deps.Experiences.GetByCreateRequest(ctx, in.RequestID); err == nil {
		if entity.Snapshot().CandidateID != in.CandidateID {
			return command.ExperienceResult{}, domain.ErrNotFound
		}
		if stored != hash {
			return command.ExperienceResult{}, domain.ErrIdempotencyConflict
		}
		return command.ExperienceResult{Experience: entity, ProfileVersion: owner.Snapshot().Version}, nil
	} else if !errors.Is(err, domain.ErrNotFound) {
		return command.ExperienceResult{}, err
	}
	entity, err := experience.New(s.deps.Core.IDs.New(), in.CandidateID, in.Details, s.deps.Core.Now())
	if err != nil {
		return command.ExperienceResult{}, err
	}
	version, err := s.childChange(ctx, in.Target, func(tx context.Context) error {
		if err := s.deps.Experiences.Create(tx, entity, in.RequestID, hash); err != nil {
			return err
		}
		return s.deps.Core.Event(tx, "ExperienceChanged", "Experience", entity.Snapshot().ID, 1)
	})
	if errors.Is(err, domain.ErrConflict) {
		entity, stored, lookup := s.deps.Experiences.GetByCreateRequest(ctx, in.RequestID)
		if lookup == nil {
			p, e := s.deps.Core.OwnedProfile(ctx, in.ActorID, in.CandidateID)
			if e != nil {
				return command.ExperienceResult{}, e
			}
			if entity.Snapshot().CandidateID != in.CandidateID {
				return command.ExperienceResult{}, domain.ErrNotFound
			}
			if stored != hash {
				return command.ExperienceResult{}, domain.ErrIdempotencyConflict
			}
			return command.ExperienceResult{Experience: entity, ProfileVersion: p.Snapshot().Version}, nil
		}
		if !errors.Is(lookup, domain.ErrNotFound) {
			return command.ExperienceResult{}, lookup
		}
	}
	if err != nil {
		return command.ExperienceResult{}, err
	}
	return command.ExperienceResult{Experience: entity, ProfileVersion: version}, nil
}
