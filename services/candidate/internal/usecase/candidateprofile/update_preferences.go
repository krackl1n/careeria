package candidateprofile

import (
	"context"

	"github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
	events "github.com/krackl1n/careeria/services/candidate/internal/event"
)

func (s *Service) UpdatePreferences(ctx context.Context, in dto.UpdatePreferences) (dto.PreferencesResult, error) {
	var result *preferences.Preferences
	version, err := s.childChange(ctx, in.Target, func(txCtx context.Context) error {
		entity, err := s.deps.Preferences.Get(txCtx, in.CandidateID)
		if err != nil {
			return err
		}

		if err := entity.ReviseCareerPlan(in.Details, s.now()); err != nil {
			return err
		}

		if err := s.deps.Preferences.Update(txCtx, entity, in.ExpectedVersion); err != nil {
			return err
		}

		result = entity
		return s.recordEvent(txCtx, events.NewCareerPreferencesChanged, in.CandidateID, entity.Version)
	})
	if err != nil {
		return dto.PreferencesResult{}, err
	}

	return dto.PreferencesResult{
		Preferences:    result,
		ProfileVersion: version,
	}, nil
}
