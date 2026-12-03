package resume

import (
	"context"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	resumedom "github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

func (s *Service) retryBegin(ctx context.Context, target command.Target, v *resumeversion.Version, hash string) (command.UploadResult, error) {
	r, err := s.ownedResume(ctx, target, v.Snapshot().ResumeID)
	if err != nil {
		return command.UploadResult{}, err
	}
	if v.Snapshot().RequestHash != hash {
		return command.UploadResult{}, domain.ErrIdempotencyConflict
	}
	p, err := s.deps.Core.OwnedProfile(ctx, target.ActorID, target.CandidateID)
	if err != nil {
		return command.UploadResult{}, err
	}
	if p.Snapshot().Lifecycle != profile.Active || r.Snapshot().Lifecycle != resumedom.Active {
		return command.UploadResult{}, domain.ErrState
	}
	if v.Snapshot().Status == resumeversion.Ready {
		return command.UploadResult{Resume: r, Version: v, ProfileVersion: p.Snapshot().Version}, nil
	}
	if v.Snapshot().Status != resumeversion.Uploading && v.Snapshot().Status != resumeversion.Checking {
		return command.UploadResult{}, domain.ErrState
	}
	return s.beginFile(ctx, target, v)
}
