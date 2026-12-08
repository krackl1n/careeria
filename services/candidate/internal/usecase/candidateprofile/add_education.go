package candidateprofile

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/education"
)

type EducationResult struct {
	Education      *education.Education
	ProfileVersion int64
}

func (s *Service) AddEducation(
	ctx context.Context,
	actorID uuid.UUID,
	candidateID uuid.UUID,
	expectedProfileVersion int64,
	requestID uuid.UUID,
	details education.Studies,
) (EducationResult, error) {
	if requestID == uuid.Nil {
		return EducationResult{}, apperr.Wrap("candidateprofile.AddEducation", domain.ErrInvalid)
	}

	owner, err := s.deps.Access.Profile(ctx, actorID, candidateID)
	if err != nil {
		return EducationResult{}, apperr.Wrap("candidateprofile.AddEducation", err)
	}

	hash, err := s.deps.Fingerprints.Education(actorID, candidateID, details)
	if err != nil {
		return EducationResult{}, apperr.Wrap("candidateprofile.AddEducation", err)
	}

	if entity, stored, err := s.deps.Creations.Education(ctx, requestID); err == nil {
		if err := entity.RequireCandidate(candidateID); err != nil {
			return EducationResult{}, err
		}

		if err := domain.MatchFingerprint(stored, hash); err != nil {
			return EducationResult{}, apperr.Wrap("candidateprofile.AddEducation", err)
		}

		return EducationResult{
			Education:      entity,
			ProfileVersion: owner.Version,
		}, nil
	} else if !errors.Is(err, domain.ErrNotFound) {
		return EducationResult{}, apperr.Wrap("candidateprofile.AddEducation", err)
	}

	entity, err := education.New(s.deps.IDs.New(), candidateID, details, s.deps.Clock.Now().UTC().Truncate(time.Microsecond))
	if err != nil {
		return EducationResult{}, apperr.Wrap("candidateprofile.AddEducation", err)
	}
	var version int64
	err = s.deps.Transactions.Do(ctx, func(txCtx context.Context) error {
		guardVersion, guardErr := s.deps.Access.Guard(txCtx, actorID, candidateID, expectedProfileVersion)
		if guardErr != nil {
			return guardErr
		}

		if err := s.deps.Educations.Create(txCtx, entity, requestID, hash); err != nil {
			return err
		}
		if eventErr := s.deps.Events.Publish(txCtx, "EducationChanged", entity.ID, 1); eventErr != nil {
			return eventErr
		}
		version = guardVersion
		return nil

	})
	if errors.Is(err, domain.ErrConflict) || errors.Is(err, domain.ErrAlreadyExists) {
		entity, stored, lookup := s.deps.Creations.Education(ctx, requestID)
		if lookup == nil {
			p, e := s.deps.Access.Profile(ctx, actorID, candidateID)
			if e != nil {
				return EducationResult{}, apperr.Wrap("candidateprofile.AddEducation", e)
			}

			if err := entity.RequireCandidate(candidateID); err != nil {
				return EducationResult{}, err
			}

			if err := domain.MatchFingerprint(stored, hash); err != nil {
				return EducationResult{}, apperr.Wrap("candidateprofile.AddEducation", err)
			}

			return EducationResult{
				Education:      entity,
				ProfileVersion: p.Version,
			}, nil
		}

		if !errors.Is(lookup, domain.ErrNotFound) {
			return EducationResult{}, apperr.Wrap("candidateprofile.AddEducation", lookup)
		}
	}

	if err != nil {
		return EducationResult{}, apperr.Wrap("candidateprofile.AddEducation", err)
	}

	return EducationResult{
		Education:      entity,
		ProfileVersion: version,
	}, nil
}
