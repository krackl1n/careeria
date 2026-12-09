package resumeupload

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	upload "github.com/krackl1n/careeria/services/candidate/internal/domain/resumeupload"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

func (s *Service) Retry(ctx context.Context, actorID, candidateID uuid.UUID, profileExpected int64, v *resumeversion.Version, hash string) (upload.Upload, error) {
	r, err := s.deps.Access.Resume(ctx, actorID, candidateID, v.ResumeID)
	if err != nil {
		return upload.Upload{}, apperr.Wrap("resume.retryBegin", err)
	}

	p, err := s.deps.Access.Profile(ctx, actorID, candidateID)
	if err != nil {
		return upload.Upload{}, apperr.Wrap("resume.retryBegin", err)
	}

	result := upload.Upload{
		Resume:         r,
		Version:        v,
		ProfileVersion: p.Version,
	}
	if err := result.RequireBegin(p, hash); err != nil {
		return upload.Upload{}, apperr.Wrap("resumeupload.Retry", err)
	}
	if result.Ready() {
		return result, nil
	}

	return s.Begin(ctx, actorID, candidateID, profileExpected, v)
}
