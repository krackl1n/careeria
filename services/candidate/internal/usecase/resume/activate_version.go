package resume

import (
	"context"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
	resumedom "github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
)

func (s *Service) ActivateResumeVersion(ctx context.Context, in command.ActivateVersion) (command.ResumeResult, error) {
	return s.changeResume(ctx, in.Target, in.ResumeID, in.ExpectedVersion, "ResumeActiveVersionChanged", func(tx context.Context, r *resumedom.Resume) error {
		v, err := s.deps.Versions.Get(tx, in.VersionID)
		if err != nil {
			return err
		}
		if v.Snapshot().Version != in.ExpectedDocumentVersion {
			return domain.ErrConflict
		}
		return r.ActivateVersion(in.ExpectedVersion, v, s.deps.Core.Now())
	})
}
