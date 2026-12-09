package candidateprofile

import (
	"context"
	"time"

	uuid "github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
)

type PreferencesResult struct {
	Preferences    *preferences.Preferences
	ProfileVersion int64
}

func (s *Service) UpdatePreferences(
	ctx context.Context,
	actorID uuid.UUID,
	candidateID uuid.UUID,
	expectedProfileVersion int64,
	expectedVersion int64,
	details preferences.CareerPlan,
) (PreferencesResult, error) {
	var result *preferences.Preferences
	var version int64
	err := s.deps.Transactions.Do(ctx, func(txCtx context.Context) error {
		guardVersion, guardErr := s.deps.Access.Guard(txCtx, actorID, candidateID, expectedProfileVersion)
		if guardErr != nil {
			return guardErr
		}

		entity, err := s.deps.Preferences.Get(txCtx, candidateID)
		if err != nil {
			return err
		}

		if err := entity.ExpectVersion(expectedVersion); err != nil {
			return err
		}

		if err := entity.ReviseCareerPlan(details, s.deps.Clock.Now().UTC().Truncate(time.Microsecond)); err != nil {
			return err
		}

		if err := s.deps.Preferences.Update(txCtx, entity, expectedVersion); err != nil {
			return err
		}

		result = entity
		if eventErr := s.deps.Events.Publish(txCtx, "CareerPreferencesChanged", candidateID, entity.Version); eventErr != nil {
			return eventErr
		}
		version = guardVersion
		return nil

	})
	if err != nil {
		return PreferencesResult{}, apperr.Wrap("candidateprofile.UpdatePreferences", err)
	}

	return PreferencesResult{
		Preferences:    result,
		ProfileVersion: version,
	}, nil
}
