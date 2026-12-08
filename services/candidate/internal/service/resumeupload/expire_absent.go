package resumeupload

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

func (s *Service) Expire(ctx context.Context, candidateID uuid.UUID, version resumeversion.Version) error {
	return s.deps.Transactions.Do(ctx, func(txCtx context.Context) error {
		if _, err := s.deps.Profiles.Lock(txCtx, candidateID); err != nil {
			return err
		}

		current, err := s.deps.Versions.Get(txCtx, version.ID)
		if err != nil {
			return err
		}

		state := *current
		changed, err := current.ExpireIfUnchanged(version.Version, s.deps.Clock.Now().UTC().Truncate(time.Microsecond))
		if err != nil {
			return err
		}
		if !changed {
			return nil
		}

		if err := s.deps.Versions.Update(txCtx, current, state.Version); err != nil {
			return err
		}

		return s.deps.Events.Publish(txCtx, "ResumeVersionExpired", state.ID, current.Version)
	})
}
