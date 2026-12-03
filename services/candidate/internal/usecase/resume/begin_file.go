package resume

import (
	"context"
	"errors"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/file"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	"github.com/krackl1n/careeria/services/candidate/internal/usecase/support"
)

func (s *Service) beginFile(ctx context.Context, target command.Target, v *resumeversion.Version) (command.UploadResult, error) {
	vs := v.Snapshot()
	response, err := s.deps.Files.Begin(ctx, file.UploadRequest{OperationID: vs.OperationID, IdentityID: target.ActorID, CandidateID: target.CandidateID, ResumeVersionID: vs.ID, Purpose: file.Purpose, OriginalFilename: vs.OriginalFilename, MaxBytes: s.limits.ResumeMaxBytes, AllowedMIMETypes: append([]string(nil), s.limits.ResumeMediaTypes...)})
	if err != nil {
		return command.UploadResult{}, errors.Join(domain.ErrDependency, err)
	}
	result, err := s.applyObservation(ctx, target, vs.ID, 0, response.Observation, false)
	if err != nil {
		return command.UploadResult{}, err
	}
	if result.Version.Snapshot().Status == resumeversion.Uploading && response.Upload == nil {
		return command.UploadResult{}, domain.ErrDependency
	}
	if response.Upload != nil {
		if err := support.UploadURL(*response.Upload, s.deps.Core.Now()); err != nil {
			return command.UploadResult{}, err
		}
		result.Upload = response.Upload
	}
	return result, nil
}
