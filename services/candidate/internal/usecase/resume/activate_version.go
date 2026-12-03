package resume

import (
	"context"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	resumedom "github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
	events "github.com/krackl1n/careeria/services/candidate/internal/event"
)

func (s *Service) ActivateResumeVersion(ctx context.Context, in dto.ActivateVersion) (dto.ResumeResult, error) {
	return s.changeResume(ctx, in.Target, in.ResumeID, in.ExpectedVersion, events.NewResumeActiveVersionChanged, func(txCtx context.Context, r *resumedom.Resume) error {
		v, err := s.deps.Versions.Get(txCtx, in.VersionID)
		if err != nil {
			return err
		}

		if v.Version != in.ExpectedDocumentVersion {
			return domain.ErrConflict
		}

		return r.ActivateVersion(v, s.now())
	})
}
