package resume

import (
	"context"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
	events "github.com/krackl1n/careeria/services/candidate/internal/event"
)

func (s *Service) CancelResumeUpload(ctx context.Context, in dto.CancelUpload) (*resumeversion.Version, error) {
	target := dto.Target{
		ActorID:     in.ActorID,
		CandidateID: in.CandidateID,
	}
	var result *resumeversion.Version
	err := s.deps.Transactions.Do(ctx, func(txCtx context.Context) error {
		v, _, err := s.ownedVersion(txCtx, target, in.VersionID)
		if err != nil {
			return err
		}

		before := v.Version
		if before != in.ExpectedVersion {
			return domain.ErrConflict
		}

		if err := v.Cancel(s.now()); err != nil {
			return err
		}

		if v.Version != before {
			if err := s.deps.Versions.Update(txCtx, v, in.ExpectedVersion); err != nil {
				return err
			}

			if err := s.recordEvent(txCtx, events.NewResumeVersionCancelled, in.VersionID, v.Version); err != nil {
				return err
			}
		}

		if err := s.scheduleCleanup(txCtx, in.CandidateID, (*v), nil, "CANCELLED"); err != nil {
			return err
		}

		result = v
		return nil
	})
	if err != nil {
		return nil, err
	}

	return result, nil
}
