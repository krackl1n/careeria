package resume

import (
	"context"
	"errors"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
	file "github.com/krackl1n/careeria/services/candidate/internal/file"
)

func (s *Service) beginFile(ctx context.Context, target dto.Target, v *resumeversion.Version) (dto.UploadResult, error) {
	vs := (*v)
	response, err := s.deps.Files.Begin(ctx, file.UploadRequest{
		OperationID:      vs.OperationID,
		IdentityID:       target.ActorID,
		CandidateID:      target.CandidateID,
		ResumeVersionID:  vs.ID,
		Purpose:          file.Purpose,
		OriginalFilename: vs.OriginalFilename,
		MaxBytes:         s.limits.ResumeMaxBytes,
		AllowedMIMETypes: append([]string(nil), s.limits.ResumeMediaTypes...),
	})
	if err != nil {
		return dto.UploadResult{}, errors.Join(domain.ErrDependency, err)
	}

	result, err := s.applyObservation(ctx, target, vs.ID, 0, response.Observation, false)
	if err != nil {
		return dto.UploadResult{}, err
	}

	if result.Version.Status == resumeversion.Uploading && response.Upload == nil {
		return dto.UploadResult{}, domain.ErrDependency
	}

	if response.Upload != nil {
		if err := file.UploadURL(*response.Upload, s.now()); err != nil {
			return dto.UploadResult{}, err
		}

		result.Upload = response.Upload
	}

	return result, nil
}
