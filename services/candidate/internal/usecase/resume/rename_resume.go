package resume

import (
	"context"

	resumedom "github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
	events "github.com/krackl1n/careeria/services/candidate/internal/event"
)

func (s *Service) RenameResume(ctx context.Context, in dto.RenameResume) (dto.ResumeResult, error) {
	return s.changeResume(ctx, in.Target, in.ResumeID, in.ExpectedVersion, events.NewResumeChanged, func(_ context.Context, r *resumedom.Resume) error {
		return r.Rename(in.Title, s.now())
	})
}
