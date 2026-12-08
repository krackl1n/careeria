package candidateprofile

import (
	"context"

	uuid "github.com/google/uuid"
)

func (s *Service) RemoveEducation(ctx context.Context, actorID uuid.UUID, candidateID uuid.UUID, expectedProfileVersion int64, id uuid.UUID, expectedVersion int64) (int64, error) {
	var profileVersion int64
	err := s.deps.Transactions.Do(ctx, func(txCtx context.Context) error {
		guardVersion, guardErr := s.deps.Access.Guard(txCtx, actorID, candidateID, expectedProfileVersion)
		if guardErr != nil {
			return guardErr

		}

		entity, err := s.deps.Educations.Get(txCtx, id)
		if err != nil {
			return err
		}

		if err := entity.RequireCandidate(candidateID); err != nil {
			return err
		}

		if err := entity.ExpectVersion(expectedVersion); err != nil {
			return err
		}

		if err := s.deps.Educations.Delete(txCtx, id, candidateID, expectedVersion); err != nil {
			return err
		}
		if eventErr := s.deps.Events.Publish(txCtx, "EducationChanged", id, expectedVersion+1); eventErr != nil {
			return eventErr
		}
		profileVersion = guardVersion
		return nil

	})
	return profileVersion, err
}
