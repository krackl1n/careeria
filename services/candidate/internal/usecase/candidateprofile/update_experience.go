package candidateprofile

import (
	"context"
	"time"

	uuid "github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
)

func (s *Service) UpdateExperience(
	ctx context.Context,
	actorID uuid.UUID,
	candidateID uuid.UUID,
	expectedProfileVersion int64,
	id uuid.UUID,
	expectedVersion int64,
	details experience.Employment,
) (ExperienceResult, error) {
	var entity *experience.Experience
	var version int64
	err := s.deps.Transactions.Do(ctx, func(txCtx context.Context) error {
		guardVersion, guardErr := s.deps.Access.Guard(txCtx, actorID, candidateID, expectedProfileVersion)
		if guardErr != nil {
			return guardErr
		}

		var err error
		entity, err = s.deps.Experiences.Get(txCtx, id)
		if err != nil {
			return err
		}

		if err := entity.RequireCandidate(candidateID); err != nil {
			return err
		}

		if err := entity.ExpectVersion(expectedVersion); err != nil {
			return err
		}

		if err := entity.CorrectEmployment(details, s.deps.Clock.Now().UTC().Truncate(time.Microsecond)); err != nil {
			return err
		}

		if err := s.deps.Experiences.Update(txCtx, entity, expectedVersion); err != nil {
			return err
		}
		if eventErr := s.deps.Events.Publish(txCtx, "ExperienceChanged", id, entity.Version); eventErr != nil {
			return eventErr
		}
		version = guardVersion
		return nil

	})
	if err != nil {
		return ExperienceResult{}, apperr.Wrap("candidateprofile.UpdateExperience", err)
	}

	return ExperienceResult{
		Experience:     entity,
		ProfileVersion: version,
	}, nil
}
