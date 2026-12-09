package resume

import (
	"context"
	"errors"
	"fmt"
	"time"

	uuid "github.com/google/uuid"
	resumedom "github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
)

type ResumeResult struct {
	Resume         *resumedom.Resume
	ProfileVersion int64
}

func (s *Service) RenameResume(
	ctx context.Context,
	actorID uuid.UUID,
	candidateID uuid.UUID,
	expectedProfileVersion int64,
	resumeID uuid.UUID,
	expectedVersion int64,
	title string,
) (ResumeResult, error) {
	var result ResumeResult
	err := s.deps.Transactions.Do(ctx, func(txCtx context.Context) error {
		pv, err := s.deps.Access.Guard(txCtx, actorID, candidateID, expectedProfileVersion)
		if err != nil {
			return err
		}
		r, err := s.deps.Access.Resume(txCtx, actorID, candidateID, resumeID)
		if err != nil {
			return err
		}
		if err := r.ExpectVersion(expectedVersion); err != nil {
			return err
		}
		before := r.Version

		now := s.deps.Clock.Now().UTC().Truncate(time.Microsecond)
		if err := r.Rename(title, now); err != nil {
			return err
		}
		result = ResumeResult{
			Resume:         r,
			ProfileVersion: pv,
		}
		if r.Version == before {
			result.ProfileVersion = expectedProfileVersion
			return errNoChange
		}
		if err := s.deps.Resumes.Update(txCtx, r, expectedVersion); err != nil {
			return err
		}
		return s.deps.Events.Publish(txCtx, "ResumeChanged", r.ID, r.Version)
	})
	if errors.Is(err, errNoChange) {
		return result, nil
	}
	if err != nil {
		return ResumeResult{}, fmt.Errorf("RenameResume: %w", err)
	}
	return result, nil
}
