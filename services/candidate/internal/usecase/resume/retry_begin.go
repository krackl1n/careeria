package resume

import (
	"context"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	resumedom "github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
)

func (s *Service) retryBegin(ctx context.Context, target dto.Target, v *resumeversion.Version, hash string) (dto.UploadResult, error) {
	r, err := s.ownedResume(ctx, target, v.ResumeID)
	if err != nil {
		return dto.UploadResult{}, err
	}

	if v.RequestHash != hash {
		return dto.UploadResult{}, domain.ErrIdempotencyConflict
	}

	p, err := s.ownedProfile(ctx, target.ActorID, target.CandidateID)
	if err != nil {
		return dto.UploadResult{}, err
	}

	if p.Lifecycle != profile.Active || r.Lifecycle != resumedom.Active {
		return dto.UploadResult{}, domain.ErrState
	}

	if v.Status == resumeversion.Ready {
		return dto.UploadResult{
			Resume:         r,
			Version:        v,
			ProfileVersion: p.Version,
		}, nil
	}

	if v.Status != resumeversion.Uploading && v.Status != resumeversion.Checking {
		return dto.UploadResult{}, domain.ErrState
	}

	return s.beginFile(ctx, target, v)
}
