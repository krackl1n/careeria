package candidateprofile

import (
	"context"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
)

func (s *Service) UpdatePreferences(ctx context.Context, in command.UpdatePreferences) (command.PreferencesResult, error) {
	for _, items := range [][]string{in.Details.DesiredRoles, in.Details.SeniorityLevels, in.Details.EmploymentTypes, in.Details.WorkFormats, in.Details.PreferredLocations} {
		if len(items) > s.limits.PreferenceItems {
			return command.PreferencesResult{}, domain.ErrInvalid
		}
	}
	var result *preferences.Preferences
	version, err := s.childChange(ctx, in.Target, func(tx context.Context) error {
		entity, err := s.deps.Preferences.Get(tx, in.CandidateID)
		if err != nil {
			return err
		}
		if err := entity.Replace(in.ExpectedVersion, in.Details, s.deps.Core.Now()); err != nil {
			return err
		}
		if err := s.deps.Preferences.Update(tx, entity, in.ExpectedVersion); err != nil {
			return err
		}
		result = entity
		return s.deps.Core.Event(tx, "CareerPreferencesChanged", "CareerPreferences", in.CandidateID, entity.Snapshot().Version)
	})
	if err != nil {
		return command.PreferencesResult{}, err
	}
	return command.PreferencesResult{Preferences: result, ProfileVersion: version}, nil
}
