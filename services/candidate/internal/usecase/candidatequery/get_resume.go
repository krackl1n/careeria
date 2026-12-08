package candidatequery

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

func (s *Service) GetResume(ctx context.Context, actor, id uuid.UUID) (view.ResumeDocument, error) {
	r, err := s.deps.Resumes.Get(ctx, id)
	if err != nil {
		return view.ResumeDocument{}, apperr.Wrap("candidatequery.GetResume", err)
	}

	rs := (*r)
	owner, err := s.deps.Access.Readable(ctx, actor, rs.CandidateID)
	if err != nil {
		return view.ResumeDocument{}, apperr.Wrap("candidatequery.GetResume", err)
	}

	result := view.ResumeDocument{Resume: rs}
	if rs.ActiveVersionID != nil {
		v, err := s.deps.Versions.Get(ctx, *rs.ActiveVersionID)
		if err != nil {
			return view.ResumeDocument{}, apperr.Wrap("candidatequery.GetResume", err)
		}

		state := (*v)
		result.ActiveVersion = &state
	}

	if !owner {
		if rs.Lifecycle != resume.Active || result.ActiveVersion == nil || result.ActiveVersion.Status != resumeversion.Ready {
			return view.ResumeDocument{}, apperr.Wrap("candidatequery.GetResume", domain.ErrNotFound)
		}

		ok, err := s.deps.Access.Check(ctx, actor, rs.CandidateID, result.ActiveVersion.ID, profile.ViewResume)
		if err != nil {
			return view.ResumeDocument{}, apperr.Wrap("candidatequery.GetResume", err)
		}

		if !ok {
			return view.ResumeDocument{}, apperr.Wrap("candidatequery.GetResume", domain.ErrNotFound)
		}
	}

	return result, nil
}
