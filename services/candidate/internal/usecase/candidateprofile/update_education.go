package candidateprofile

import (
	"context"
	"time"

	uuid "github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/education"
)

func (s *Service) UpdateEducation(
	ctx context.Context,
	actorID uuid.UUID,
	candidateID uuid.UUID,
	expectedProfileVersion int64,
	id uuid.UUID,
	expectedVersion int64,
	details education.Studies,
) (EducationResult, error) {
	var entity *education.Education
	var version int64
	err := s.deps.Transactions.Do(ctx, func(txCtx context.Context) error {
		guardVersion, guardErr := s.deps.Access.Guard(txCtx, actorID, candidateID, expectedProfileVersion)
		if guardErr != nil {
			return guardErr
		}

		var err error
		entity, err = s.deps.Educations.Get(txCtx, id)
		if err != nil {
			return err
		}

		if err := entity.RequireCandidate(candidateID); err != nil {
			return err
		}

		if err := entity.ExpectVersion(expectedVersion); err != nil {
			return err
		}

		if err := entity.ReviseStudies(details, s.deps.Clock.Now().UTC().Truncate(time.Microsecond)); err != nil {
			return err
		}

		if err := s.deps.Educations.Update(txCtx, entity, expectedVersion); err != nil {
			return err
		}
		if eventErr := s.deps.Events.Publish(txCtx, "EducationChanged", id, entity.Version); eventErr != nil {
			return eventErr
		}
		version = guardVersion
		return nil

	})
	if err != nil {
		return EducationResult{}, apperr.Wrap("candidateprofile.UpdateEducation", err)
	}

	return EducationResult{
		Education:      entity,
		ProfileVersion: version,
	}, nil
}
