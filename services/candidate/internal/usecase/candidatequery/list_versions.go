package candidatequery

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/readmodel"
)

func (s *Service) ListResumeVersions(ctx context.Context, actor, resumeID uuid.UUID, limit int, before *int32) (view.VersionPage, error) {
	r, err := s.deps.Resumes.Get(ctx, resumeID)
	if err != nil {
		return view.VersionPage{}, apperr.Wrap("candidatequery.ListResumeVersions", err)
	}

	owner, err := s.deps.Access.Readable(ctx, actor, r.CandidateID)
	if err != nil {
		return view.VersionPage{}, apperr.Wrap("candidatequery.ListResumeVersions", err)
	}

	if !owner {
		return view.VersionPage{}, apperr.Wrap("candidatequery.ListResumeVersions", domain.ErrNotFound)
	}

	return s.deps.Reader.ListVersions(ctx, resumeID, limit, before)
}
