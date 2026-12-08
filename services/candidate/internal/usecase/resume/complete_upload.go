package resume

import (
	"context"
	"errors"

	uuid "github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	upload "github.com/krackl1n/careeria/services/candidate/internal/domain/resumeupload"
)

func (s *Service) CompleteResumeUpload(
	ctx context.Context,
	actorID uuid.UUID,
	candidateID uuid.UUID,
	expectedProfileVersion int64,
	versionID uuid.UUID,
	expectedVersion int64,
) (upload.Upload, error) {
	p, err := s.deps.Access.Profile(ctx, actorID, candidateID)
	if err != nil {
		return upload.Upload{}, apperr.Wrap("resume.CompleteResumeUpload", err)
	}

	v, r, err := s.deps.Access.Version(ctx, actorID, candidateID, versionID)
	if err != nil {
		return upload.Upload{}, apperr.Wrap("resume.CompleteResumeUpload", err)
	}

	result := upload.Upload{
		Version:        v,
		Resume:         r,
		ProfileVersion: p.Version,
	}
	ready, err := result.PrepareCompletion(p, expectedVersion, expectedProfileVersion)
	if err != nil {
		return upload.Upload{}, apperr.Wrap("resume.CompleteResumeUpload", err)
	}
	if ready {
		return result, nil
	}

	observation, err := s.deps.Files.Complete(ctx, v.OperationID)
	if err != nil {
		return upload.Upload{}, errors.Join(domain.ErrDependency, err)
	}

	return s.deps.Uploads.Apply(ctx, actorID, candidateID, expectedProfileVersion, versionID, expectedVersion, observation, false)
}
