package candidateprofile

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
)

type ExperienceResult struct {
	Experience     *experience.Experience
	ProfileVersion int64
}

func (s *Service) AddExperience(
	ctx context.Context,
	actorID uuid.UUID,
	candidateID uuid.UUID,
	expectedProfileVersion int64,
	requestID uuid.UUID,
	details experience.Employment,
) (ExperienceResult, error) {
	if requestID == uuid.Nil {
		return ExperienceResult{}, apperr.Wrap("candidateprofile.AddExperience", domain.ErrInvalid)
	}

	owner, err := s.deps.Access.Profile(ctx, actorID, candidateID)
	if err != nil {
		return ExperienceResult{}, apperr.Wrap("candidateprofile.AddExperience", err)
	}

	hash, err := s.deps.Fingerprints.Experience(actorID, candidateID, details)
	if err != nil {
		return ExperienceResult{}, apperr.Wrap("candidateprofile.AddExperience", err)
	}

	if entity, stored, err := s.deps.Creations.Experience(ctx, requestID); err == nil {
		if err := entity.RequireCandidate(candidateID); err != nil {
			return ExperienceResult{}, err
		}

		if err := domain.MatchFingerprint(stored, hash); err != nil {
			return ExperienceResult{}, apperr.Wrap("candidateprofile.AddExperience", err)
		}

		return ExperienceResult{
			Experience:     entity,
			ProfileVersion: owner.Version,
		}, nil
	} else if !errors.Is(err, domain.ErrNotFound) {
		return ExperienceResult{}, apperr.Wrap("candidateprofile.AddExperience", err)
	}

	entity, err := experience.New(s.deps.IDs.New(), candidateID, details, s.deps.Clock.Now().UTC().Truncate(time.Microsecond))
	if err != nil {
		return ExperienceResult{}, apperr.Wrap("candidateprofile.AddExperience", err)
	}
	var version int64
	err = s.deps.Transactions.Do(ctx, func(txCtx context.Context) error {
		guardVersion, guardErr := s.deps.Access.Guard(txCtx, actorID, candidateID, expectedProfileVersion)
		if guardErr != nil {
			return guardErr
		}

		if err := s.deps.Experiences.Create(txCtx, entity, requestID, hash); err != nil {
			return err
		}
		if eventErr := s.deps.Events.Publish(txCtx, "ExperienceChanged", entity.ID, 1); eventErr != nil {
			return eventErr
		}
		version = guardVersion
		return nil

	})
	if errors.Is(err, domain.ErrConflict) || errors.Is(err, domain.ErrAlreadyExists) {
		entity, stored, lookup := s.deps.Creations.Experience(ctx, requestID)
		if lookup == nil {
			p, e := s.deps.Access.Profile(ctx, actorID, candidateID)
			if e != nil {
				return ExperienceResult{}, apperr.Wrap("candidateprofile.AddExperience", e)
			}

			if err := entity.RequireCandidate(candidateID); err != nil {
				return ExperienceResult{}, err
			}

			if err := domain.MatchFingerprint(stored, hash); err != nil {
				return ExperienceResult{}, apperr.Wrap("candidateprofile.AddExperience", err)
			}

			return ExperienceResult{
				Experience:     entity,
				ProfileVersion: p.Version,
			}, nil
		}

		if !errors.Is(lookup, domain.ErrNotFound) {
			return ExperienceResult{}, apperr.Wrap("candidateprofile.AddExperience", lookup)
		}
	}

	if err != nil {
		return ExperienceResult{}, apperr.Wrap("candidateprofile.AddExperience", err)
	}

	return ExperienceResult{
		Experience:     entity,
		ProfileVersion: version,
	}, nil
}
