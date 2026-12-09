package resumeupload

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	upload "github.com/krackl1n/careeria/services/candidate/internal/domain/resumeupload"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

func (s *Service) Begin(ctx context.Context, actorID, candidateID uuid.UUID, profileExpected int64, v *resumeversion.Version) (upload.Upload, error) {
	vs := (*v)
	response, err := s.deps.Files.Begin(ctx, vs.OperationID, actorID, candidateID, vs.ID, vs.OriginalFilename)
	if err != nil {
		return upload.Upload{}, errors.Join(domain.ErrDependency, err)
	}

	result, err := s.Apply(ctx, actorID, candidateID, profileExpected, vs.ID, 0, response.Observation, false)
	if err != nil {
		return upload.Upload{}, apperr.Wrap("resume.beginFile", err)
	}

	if response.Upload != nil {
		result.Upload = response.Upload
	}

	if err := result.RequireInstructions(); err != nil {
		return upload.Upload{}, apperr.Wrap("resumeupload.Begin", err)
	}
	return result, nil
}
