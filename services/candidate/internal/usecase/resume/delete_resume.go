package resume

import (
	"context"
	"errors"
	"time"

	uuid "github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	resume "github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	resumepreference "github.com/krackl1n/careeria/services/candidate/internal/domain/resumepreference"
)

type DeleteResult struct {
	Resume         *resume.Resume
	Preference     *resumepreference.Preference
	ProfileVersion int64
}

func (s *Service) DeleteResume(
	ctx context.Context,
	actorID uuid.UUID,
	candidateID uuid.UUID,
	expectedProfileVersion int64,
	resumeID uuid.UUID,
	expectedVersion int64,
	expectedPreferenceVersion int64,
) (DeleteResult, error) {
	var result DeleteResult
	err := s.deps.Transactions.Do(ctx, func(txCtx context.Context) error {
		pv, err := s.deps.Access.Guard(txCtx, actorID, candidateID, expectedProfileVersion)
		if err != nil {
			return err
		}

		r, err := s.deps.Access.Resume(txCtx, actorID, candidateID, resumeID)
		if err != nil {
			return err
		}

		pref, err := s.deps.Preferences.Get(txCtx, candidateID)
		if err != nil {
			return err
		}

		if err := pref.ExpectVersion(expectedPreferenceVersion); err != nil {
			return err
		}

		before := r.Version
		if err := r.ExpectVersion(expectedVersion); err != nil {
			return err
		}

		if err := r.Delete(s.deps.Clock.Now().UTC().Truncate(time.Microsecond)); err != nil {
			return err
		}

		result = DeleteResult{
			Resume:         r,
			Preference:     pref,
			ProfileVersion: pv,
		}
		if before == r.Version {
			result.ProfileVersion = expectedProfileVersion
			return errNoChange
		}

		preferenceBefore := pref.Version
		if err := pref.RemoveResume(resumeID, s.deps.Clock.Now().UTC().Truncate(time.Microsecond)); err != nil {
			return err
		}
		if pref.Version != preferenceBefore {

			if err := s.deps.Preferences.Update(txCtx, pref, expectedPreferenceVersion); err != nil {
				return err
			}

			if err := s.deps.Events.Publish(txCtx, "PrimaryResumeChanged", candidateID, pref.Version); err != nil {
				return err
			}
		}

		if err := s.deps.Resumes.Update(txCtx, r, expectedVersion); err != nil {
			return err
		}

		var cursor *int32
		for {
			page, err := s.deps.Reader.ListVersions(txCtx, resumeID, 100, cursor)
			if err != nil {
				return err
			}

			if err := s.deps.Uploads.ScheduleMany(txCtx, page.Versions, "DELETED"); err != nil {
				return err
			}

			if page.NextOrdinal == nil {
				break
			}

			cursor = page.NextOrdinal
		}

		return s.deps.Events.Publish(txCtx, "ResumeDeleted", resumeID, r.Version)
	})
	if errors.Is(err, errNoChange) {
		return result, nil
	}

	if err != nil {
		return DeleteResult{}, apperr.Wrap("resume.DeleteResume", err)
	}

	return result, nil
}
