package candidatequery

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/candidateview"
)

func (s *Service) ListResumeVersions(ctx context.Context, actor, resumeID uuid.UUID, limit int, before *int32) (view.VersionPage, error) {
	r, err := s.deps.Resumes.Get(ctx, resumeID)
	if err != nil {
		return view.VersionPage{}, err
	}
	owner, err := s.readableProfile(ctx, actor, r.Snapshot().CandidateID)
	if err != nil {
		return view.VersionPage{}, err
	}
	if !owner {
		return view.VersionPage{}, domain.ErrNotFound
	}
	return s.deps.Reader.ListVersions(ctx, resumeID, limit, before)
}
