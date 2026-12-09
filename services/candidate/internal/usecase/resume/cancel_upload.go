package resume

import (
	"context"
	"time"

	uuid "github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

func (s *Service) CancelResumeUpload(ctx context.Context, actorID uuid.UUID, candidateID uuid.UUID, versionID uuid.UUID, expectedVersion int64) (*resumeversion.Version, error) {
	var result *resumeversion.Version
	err := s.deps.Transactions.Do(ctx, func(txCtx context.Context) error {
		v, _, err := s.deps.Access.Version(txCtx, actorID, candidateID, versionID)
		if err != nil {
			return err
		}

		before := v.Version
		if err := v.ExpectVersion(expectedVersion); err != nil {
			return err
		}

		if err := v.Cancel(s.deps.Clock.Now().UTC().Truncate(time.Microsecond)); err != nil {
			return err
		}

		if v.Version != before {
			if err := s.deps.Versions.Update(txCtx, v, expectedVersion); err != nil {
				return err
			}

			if err := s.deps.Events.Publish(txCtx, "ResumeVersionCancelled", versionID, v.Version); err != nil {
				return err
			}
		}

		if err := s.deps.Uploads.Schedule(txCtx, candidateID, (*v), nil, "CANCELLED"); err != nil {
			return err
		}

		result = v
		return nil
	})
	if err != nil {
		return nil, apperr.Wrap("resume.CancelResumeUpload", err)
	}

	return result, nil
}
