package resume

import (
	"context"
	"errors"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	resumedom "github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

func (s *Service) CompleteResumeUpload(ctx context.Context, in command.CompleteUpload) (command.UploadResult, error) {
	p, err := s.deps.Core.OwnedProfile(ctx, in.ActorID, in.CandidateID)
	if err != nil {
		return command.UploadResult{}, err
	}
	v, r, err := s.ownedVersion(ctx, in.Target, in.VersionID)
	if err != nil {
		return command.UploadResult{}, err
	}
	if v.Snapshot().Version != in.ExpectedVersion || p.Snapshot().Version != in.ExpectedProfileVersion {
		return command.UploadResult{}, domain.ErrConflict
	}
	if p.Snapshot().Lifecycle != profile.Active || r.Snapshot().Lifecycle != resumedom.Active {
		return command.UploadResult{}, domain.ErrState
	}
	if v.Snapshot().Status == resumeversion.Ready {
		return command.UploadResult{Version: v, Resume: r, ProfileVersion: p.Snapshot().Version}, nil
	}
	if v.Snapshot().Status != resumeversion.Uploading && v.Snapshot().Status != resumeversion.Checking {
		return command.UploadResult{}, domain.ErrState
	}
	observation, err := s.deps.Files.Complete(ctx, v.Snapshot().OperationID)
	if err != nil {
		return command.UploadResult{}, errors.Join(domain.ErrDependency, err)
	}
	return s.applyObservation(ctx, in.Target, in.VersionID, in.ExpectedVersion, observation, false)
}
