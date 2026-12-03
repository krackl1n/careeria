package candidateprofile

import (
	"context"
	"errors"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/education"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
	events "github.com/krackl1n/careeria/services/candidate/internal/event"
	"github.com/krackl1n/careeria/services/candidate/internal/requesthash"
)

func (s *Service) AddEducation(ctx context.Context, in dto.AddEducation) (dto.EducationResult, error) {
	if in.RequestID == uuid.Nil {
		return dto.EducationResult{}, domain.ErrInvalid
	}

	owner, err := s.ownedProfile(ctx, in.ActorID, in.CandidateID)
	if err != nil {
		return dto.EducationResult{}, err
	}

	hash, err := requesthash.Hash(struct {
		Actor     uuid.UUID
		Candidate uuid.UUID
		Details   education.Studies
	}{in.ActorID, in.CandidateID, in.Details})
	if err != nil {
		return dto.EducationResult{}, err
	}

	if entity, stored, err := s.deps.Educations.GetByCreateRequest(ctx, in.RequestID); err == nil {
		if entity.CandidateID != in.CandidateID {
			return dto.EducationResult{}, domain.ErrNotFound
		}

		if stored != hash {
			return dto.EducationResult{}, domain.ErrIdempotencyConflict
		}

		return dto.EducationResult{
			Education:      entity,
			ProfileVersion: owner.Version,
		}, nil
	} else if !errors.Is(err, domain.ErrNotFound) {
		return dto.EducationResult{}, err
	}

	entity, err := education.New(s.deps.IDs.New(), in.CandidateID, in.Details, s.now())
	if err != nil {
		return dto.EducationResult{}, err
	}

	version, err := s.childChange(ctx, in.Target, func(txCtx context.Context) error {
		if err := s.deps.Educations.Create(txCtx, entity, in.RequestID, hash); err != nil {
			return err
		}

		return s.recordEvent(txCtx, events.NewEducationChanged, entity.ID, 1)
	})
	if errors.Is(err, domain.ErrConflict) {
		entity, stored, lookup := s.deps.Educations.GetByCreateRequest(ctx, in.RequestID)
		if lookup == nil {
			p, e := s.ownedProfile(ctx, in.ActorID, in.CandidateID)
			if e != nil {
				return dto.EducationResult{}, e
			}

			if entity.CandidateID != in.CandidateID {
				return dto.EducationResult{}, domain.ErrNotFound
			}

			if stored != hash {
				return dto.EducationResult{}, domain.ErrIdempotencyConflict
			}

			return dto.EducationResult{
				Education:      entity,
				ProfileVersion: p.Version,
			}, nil
		}

		if !errors.Is(lookup, domain.ErrNotFound) {
			return dto.EducationResult{}, lookup
		}
	}

	if err != nil {
		return dto.EducationResult{}, err
	}

	return dto.EducationResult{
		Education:      entity,
		ProfileVersion: version,
	}, nil
}
