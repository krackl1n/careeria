package resume

import (
	"context"

	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
	resumedom "github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
)

func (s *Service) RenameResume(ctx context.Context, in command.RenameResume) (command.ResumeResult, error) {
	return s.changeResume(ctx, in.Target, in.ResumeID, in.ExpectedVersion, "ResumeChanged", func(_ context.Context, r *resumedom.Resume) error {
		return r.Rename(in.ExpectedVersion, in.Title, s.deps.Core.Now())
	})
}
