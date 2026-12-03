package resume

import (
	"context"
	"errors"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
	events "github.com/krackl1n/careeria/services/candidate/internal/event"
)

func (s *Service) DeleteResume(ctx context.Context, in dto.DeleteResume) (dto.DeleteResult, error) {
	var result dto.DeleteResult
	err := s.deps.Transactions.Do(ctx, func(txCtx context.Context) error {
		pv, err := s.guardProfile(txCtx, in.Target)
		if err != nil {
			return err
		}

		r, err := s.ownedResume(txCtx, in.Target, in.ResumeID)
		if err != nil {
			return err
		}

		pref, err := s.deps.Preferences.Get(txCtx, in.CandidateID)
		if err != nil {
			return err
		}

		if pref.Version != in.ExpectedPreferenceVersion {
			return domain.ErrConflict
		}

		before := r.Version
		if before != in.ExpectedVersion {
			return domain.ErrConflict
		}

		if err := r.Delete(s.now()); err != nil {
			return err
		}

		result = dto.DeleteResult{
			Resume:         r,
			Preference:     pref,
			ProfileVersion: pv,
		}
		if before == r.Version {
			result.ProfileVersion = in.ExpectedProfileVersion
			return errNoChange
		}

		if pref.PrimaryResumeID != nil && *pref.PrimaryResumeID == in.ResumeID {
			if err := pref.Clear(s.now()); err != nil {
				return err
			}

			if err := s.deps.Preferences.Update(txCtx, pref, in.ExpectedPreferenceVersion); err != nil {
				return err
			}

			if err := s.recordEvent(txCtx, events.NewPrimaryResumeChanged, in.CandidateID, pref.Version); err != nil {
				return err
			}
		}

		if err := s.deps.Resumes.Update(txCtx, r, in.ExpectedVersion); err != nil {
			return err
		}

		var cursor *int32
		for {
			page, err := s.deps.Reader.ListVersions(txCtx, in.ResumeID, 100, cursor)
			if err != nil {
				return err
			}

			for _, v := range page.Versions {
				if err := s.scheduleCleanup(txCtx, in.CandidateID, v, nil, "DELETED"); err != nil {
					return err
				}
			}

			if page.NextOrdinal == nil {
				break
			}

			cursor = page.NextOrdinal
		}

		return s.recordEvent(txCtx, events.NewResumeDeleted, in.ResumeID, r.Version)
	})
	if errors.Is(err, errNoChange) {
		return result, nil
	}

	if err != nil {
		return dto.DeleteResult{}, err
	}

	return result, nil
}
