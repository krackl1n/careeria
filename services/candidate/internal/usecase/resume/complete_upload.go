package resume

import (
	"context"
	"errors"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	resumedom "github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
)

func (s *Service) CompleteResumeUpload(ctx context.Context, in dto.CompleteUpload) (dto.UploadResult, error) {
	p, err := s.ownedProfile(ctx, in.ActorID, in.CandidateID)
	if err != nil {
		return dto.UploadResult{}, err
	}

	v, r, err := s.ownedVersion(ctx, in.Target, in.VersionID)
	if err != nil {
		return dto.UploadResult{}, err
	}

	if v.Version != in.ExpectedVersion || p.Version != in.ExpectedProfileVersion {
		return dto.UploadResult{}, domain.ErrConflict
	}

	if p.Lifecycle != profile.Active || r.Lifecycle != resumedom.Active {
		return dto.UploadResult{}, domain.ErrState
	}

	if v.Status == resumeversion.Ready {
		return dto.UploadResult{
			Version:        v,
			Resume:         r,
			ProfileVersion: p.Version,
		}, nil
	}

	if v.Status != resumeversion.Uploading && v.Status != resumeversion.Checking {
		return dto.UploadResult{}, domain.ErrState
	}

	observation, err := s.deps.Files.Complete(ctx, v.OperationID)
	if err != nil {
		return dto.UploadResult{}, errors.Join(domain.ErrDependency, err)
	}

	return s.applyObservation(ctx, in.Target, in.VersionID, in.ExpectedVersion, observation, false)
}
