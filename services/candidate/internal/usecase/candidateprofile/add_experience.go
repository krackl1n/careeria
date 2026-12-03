package candidateprofile

import (
	"context"
	"errors"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
	events "github.com/krackl1n/careeria/services/candidate/internal/event"
	"github.com/krackl1n/careeria/services/candidate/internal/requesthash"
)

func (s *Service) AddExperience(ctx context.Context, in dto.AddExperience) (dto.ExperienceResult, error) {
	if in.RequestID == uuid.Nil {
		return dto.ExperienceResult{}, domain.ErrInvalid
	}

	owner, err := s.ownedProfile(ctx, in.ActorID, in.CandidateID)
	if err != nil {
		return dto.ExperienceResult{}, err
	}

	hash, err := requesthash.Hash(struct {
		Actor     uuid.UUID
		Candidate uuid.UUID
		Details   experience.Employment
	}{in.ActorID, in.CandidateID, in.Details})
	if err != nil {
		return dto.ExperienceResult{}, err
	}

	if entity, stored, err := s.deps.Experiences.GetByCreateRequest(ctx, in.RequestID); err == nil {
		if entity.CandidateID != in.CandidateID {
			return dto.ExperienceResult{}, domain.ErrNotFound
		}

		if stored != hash {
			return dto.ExperienceResult{}, domain.ErrIdempotencyConflict
		}

		return dto.ExperienceResult{
			Experience:     entity,
			ProfileVersion: owner.Version,
		}, nil
	} else if !errors.Is(err, domain.ErrNotFound) {
		return dto.ExperienceResult{}, err
	}

	entity, err := experience.New(s.deps.IDs.New(), in.CandidateID, in.Details, s.now())
	if err != nil {
		return dto.ExperienceResult{}, err
	}

	version, err := s.childChange(ctx, in.Target, func(txCtx context.Context) error {
		if err := s.deps.Experiences.Create(txCtx, entity, in.RequestID, hash); err != nil {
			return err
		}

		return s.recordEvent(txCtx, events.NewExperienceChanged, entity.ID, 1)
	})
	if errors.Is(err, domain.ErrConflict) {
		entity, stored, lookup := s.deps.Experiences.GetByCreateRequest(ctx, in.RequestID)
		if lookup == nil {
			p, e := s.ownedProfile(ctx, in.ActorID, in.CandidateID)
			if e != nil {
				return dto.ExperienceResult{}, e
			}

			if entity.CandidateID != in.CandidateID {
				return dto.ExperienceResult{}, domain.ErrNotFound
			}

			if stored != hash {
				return dto.ExperienceResult{}, domain.ErrIdempotencyConflict
			}

			return dto.ExperienceResult{
				Experience:     entity,
				ProfileVersion: p.Version,
			}, nil
		}

		if !errors.Is(lookup, domain.ErrNotFound) {
			return dto.ExperienceResult{}, lookup
		}
	}

	if err != nil {
		return dto.ExperienceResult{}, err
	}

	return dto.ExperienceResult{
		Experience:     entity,
		ProfileVersion: version,
	}, nil
}
