package resume

import (
	"context"

	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

// A definitive negative lookup permits expiring a stranded local Begin. Unknown
// outcomes must keep retrying and never discard a potentially created binding.
func (s *Service) expireAbsent(ctx context.Context, version resumeversion.State) error {
	r, err := s.deps.Resumes.Get(ctx, version.ResumeID)
	if err != nil {
		return err
	}
	return s.deps.Core.Transactions.Do(ctx, func(tx context.Context) error {
		if _, err := s.deps.Core.Profiles.Lock(tx, r.Snapshot().CandidateID); err != nil {
			return err
		}
		current, err := s.deps.Versions.Get(tx, version.ID)
		if err != nil {
			return err
		}
		state := current.Snapshot()
		if state.Status != resumeversion.Uploading && state.Status != resumeversion.Checking {
			return nil
		}
		if state.Version != version.Version {
			return nil
		}
		if err := current.Expire(state.Version, s.deps.Core.Now()); err != nil {
			return err
		}
		if err := s.deps.Versions.Update(tx, current, state.Version); err != nil {
			return err
		}
		return s.deps.Core.Event(tx, "ResumeVersionExpired", "ResumeVersion", state.ID, current.Snapshot().Version)
	})
}
