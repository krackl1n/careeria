package resume

import (
	"context"

	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	events "github.com/krackl1n/careeria/services/candidate/internal/event"
)

func (s *Service) expireAbsent(ctx context.Context, version resumeversion.Version) error {
	r, err := s.deps.Resumes.Get(ctx, version.ResumeID)
	if err != nil {
		return err
	}

	return s.deps.Transactions.Do(ctx, func(txCtx context.Context) error {
		if _, err := s.deps.Profiles.Lock(txCtx, r.CandidateID); err != nil {
			return err
		}

		current, err := s.deps.Versions.Get(txCtx, version.ID)
		if err != nil {
			return err
		}

		state := (*current)
		if state.Status != resumeversion.Uploading && state.Status != resumeversion.Checking {
			return nil
		}

		if state.Version != version.Version {
			return nil
		}

		if err := current.Expire(s.now()); err != nil {
			return err
		}

		if err := s.deps.Versions.Update(txCtx, current, state.Version); err != nil {
			return err
		}

		return s.recordEvent(txCtx, events.NewResumeVersionExpired, state.ID, current.Version)
	})
}
