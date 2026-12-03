package candidateprofile

import (
	"context"
	"errors"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/education"
	"github.com/krackl1n/careeria/services/candidate/internal/usecase/support"
)

func (s *Service) AddEducation(ctx context.Context, in command.AddEducation) (command.EducationResult, error) {
	if in.RequestID == uuid.Nil {
		return command.EducationResult{}, domain.ErrInvalid
	}
	owner, err := s.deps.Core.OwnedProfile(ctx, in.ActorID, in.CandidateID)
	if err != nil {
		return command.EducationResult{}, err
	}
	hash, err := support.Hash(struct {
		Actor, Candidate uuid.UUID
		Details          education.Details
	}{in.ActorID, in.CandidateID, in.Details})
	if err != nil {
		return command.EducationResult{}, err
	}
	if entity, stored, err := s.deps.Educations.GetByCreateRequest(ctx, in.RequestID); err == nil {
		if entity.Snapshot().CandidateID != in.CandidateID {
			return command.EducationResult{}, domain.ErrNotFound
		}
		if stored != hash {
			return command.EducationResult{}, domain.ErrIdempotencyConflict
		}
		return command.EducationResult{Education: entity, ProfileVersion: owner.Snapshot().Version}, nil
	} else if !errors.Is(err, domain.ErrNotFound) {
		return command.EducationResult{}, err
	}
	entity, err := education.New(s.deps.Core.IDs.New(), in.CandidateID, in.Details, s.deps.Core.Now())
	if err != nil {
		return command.EducationResult{}, err
	}
	version, err := s.childChange(ctx, in.Target, func(tx context.Context) error {
		if err := s.deps.Educations.Create(tx, entity, in.RequestID, hash); err != nil {
			return err
		}
		return s.deps.Core.Event(tx, "EducationChanged", "Education", entity.Snapshot().ID, 1)
	})
	if errors.Is(err, domain.ErrConflict) {
		entity, stored, lookup := s.deps.Educations.GetByCreateRequest(ctx, in.RequestID)
		if lookup == nil {
			p, e := s.deps.Core.OwnedProfile(ctx, in.ActorID, in.CandidateID)
			if e != nil {
				return command.EducationResult{}, e
			}
			if entity.Snapshot().CandidateID != in.CandidateID {
				return command.EducationResult{}, domain.ErrNotFound
			}
			if stored != hash {
				return command.EducationResult{}, domain.ErrIdempotencyConflict
			}
			return command.EducationResult{Education: entity, ProfileVersion: p.Snapshot().Version}, nil
		}
		if !errors.Is(lookup, domain.ErrNotFound) {
			return command.EducationResult{}, lookup
		}
	}
	if err != nil {
		return command.EducationResult{}, err
	}
	return command.EducationResult{Education: entity, ProfileVersion: version}, nil
}
