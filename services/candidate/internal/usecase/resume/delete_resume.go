package resume

import (
	"context"
	"errors"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
)

func (s *Service) DeleteResume(ctx context.Context, in command.DeleteResume) (command.DeleteResult, error) {
	var result command.DeleteResult
	err := s.deps.Core.Transactions.Do(ctx, func(tx context.Context) error {
		pv, err := s.deps.Core.Guard(tx, in.Target)
		if err != nil {
			return err
		}
		r, err := s.ownedResume(tx, in.Target, in.ResumeID)
		if err != nil {
			return err
		}
		pref, err := s.deps.Preferences.Get(tx, in.CandidateID)
		if err != nil {
			return err
		}
		if pref.Snapshot().Version != in.ExpectedPreferenceVersion {
			return domain.ErrConflict
		}
		before := r.Snapshot().Version
		if err := r.Delete(in.ExpectedVersion, s.deps.Core.Now()); err != nil {
			return err
		}
		result = command.DeleteResult{Resume: r, Preference: pref, ProfileVersion: pv}
		if before == r.Snapshot().Version {
			result.ProfileVersion = in.ExpectedProfileVersion
			return errNoChange
		}
		if pref.Snapshot().PrimaryResumeID != nil && *pref.Snapshot().PrimaryResumeID == in.ResumeID {
			if err := pref.Clear(in.ExpectedPreferenceVersion, s.deps.Core.Now()); err != nil {
				return err
			}
			if err := s.deps.Preferences.Update(tx, pref, in.ExpectedPreferenceVersion); err != nil {
				return err
			}
			if err := s.deps.Core.Event(tx, "PrimaryResumeChanged", "CandidateResumePreference", in.CandidateID, pref.Snapshot().Version); err != nil {
				return err
			}
		}
		if err := s.deps.Resumes.Update(tx, r, in.ExpectedVersion); err != nil {
			return err
		}
		var cursor *int32
		for {
			page, err := s.deps.Reader.ListVersions(tx, in.ResumeID, 100, cursor)
			if err != nil {
				return err
			}
			for _, v := range page.Versions {
				if err := s.scheduleCleanup(tx, in.CandidateID, v, nil, "DELETED"); err != nil {
					return err
				}
			}
			if page.NextOrdinal == nil {
				break
			}
			cursor = page.NextOrdinal
		}
		return s.deps.Core.Event(tx, "ResumeDeleted", "Resume", in.ResumeID, r.Snapshot().Version)
	})
	if errors.Is(err, errNoChange) {
		return result, nil
	}
	if err != nil {
		return command.DeleteResult{}, err
	}
	return result, nil
}
