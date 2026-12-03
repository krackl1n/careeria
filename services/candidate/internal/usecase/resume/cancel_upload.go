package resume

import (
	"context"

	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

func (s *Service) CancelResumeUpload(ctx context.Context, in command.CancelUpload) (*resumeversion.Version, error) {
	target := command.Target{ActorID: in.ActorID, CandidateID: in.CandidateID}
	var result *resumeversion.Version
	err := s.deps.Core.Transactions.Do(ctx, func(tx context.Context) error {
		v, _, err := s.ownedVersion(tx, target, in.VersionID)
		if err != nil {
			return err
		}
		before := v.Snapshot().Version
		if err := v.Cancel(in.ExpectedVersion, s.deps.Core.Now()); err != nil {
			return err
		}
		if v.Snapshot().Version != before {
			if err := s.deps.Versions.Update(tx, v, in.ExpectedVersion); err != nil {
				return err
			}
			if err := s.deps.Core.Event(tx, "ResumeVersionCancelled", "ResumeVersion", in.VersionID, v.Snapshot().Version); err != nil {
				return err
			}
		}
		if err := s.scheduleCleanup(tx, in.CandidateID, v.Snapshot(), nil, "CANCELLED"); err != nil {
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
