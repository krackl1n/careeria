package candidatequery

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/access"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/candidateview"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

func (s *Service) GetResume(ctx context.Context, actor, id uuid.UUID) (view.ResumeDocument, error) {
	r, err := s.deps.Resumes.Get(ctx, id)
	if err != nil {
		return view.ResumeDocument{}, err
	}
	rs := r.Snapshot()
	owner, err := s.readableProfile(ctx, actor, rs.CandidateID)
	if err != nil {
		return view.ResumeDocument{}, err
	}
	result := view.ResumeDocument{Resume: rs}
	if rs.ActiveVersionID != nil {
		v, err := s.deps.Versions.Get(ctx, *rs.ActiveVersionID)
		if err != nil {
			return view.ResumeDocument{}, err
		}
		state := v.Snapshot()
		result.ActiveVersion = &state
	}
	if !owner {
		if rs.Lifecycle != resume.Active || result.ActiveVersion == nil || result.ActiveVersion.Status != resumeversion.Ready {
			return view.ResumeDocument{}, domain.ErrNotFound
		}
		ok, err := s.check(ctx, actor, rs.CandidateID, result.ActiveVersion.ID, access.ViewResume)
		if err != nil {
			return view.ResumeDocument{}, err
		}
		if !ok {
			return view.ResumeDocument{}, domain.ErrNotFound
		}
	}
	return result, nil
}
