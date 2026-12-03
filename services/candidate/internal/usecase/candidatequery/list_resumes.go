package candidatequery

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/access"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/candidateview"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
)

func (s *Service) ListResumes(ctx context.Context, actor, candidate uuid.UUID, limit int, cursor *view.Cursor) (view.ResumePage, error) {
	owner, err := s.readableProfile(ctx, actor, candidate)
	if err != nil {
		return view.ResumePage{}, err
	}
	if owner {
		return s.deps.Reader.ListResumes(ctx, candidate, true, limit, cursor)
	}
	if limit < 1 || limit > 100 {
		return view.ResumePage{}, domain.ErrInvalid
	}
	raw, err := s.deps.Reader.ListResumes(ctx, candidate, false, 100, cursor)
	if err != nil {
		return view.ResumePage{}, err
	}
	result := view.ResumePage{Resumes: []resume.State{}}
	for i, item := range raw.Resumes {
		if item.ActiveVersionID == nil {
			continue
		}
		ok, err := s.check(ctx, actor, candidate, *item.ActiveVersionID, access.ViewResume)
		if err != nil {
			return view.ResumePage{}, err
		}
		if ok {
			result.Resumes = append(result.Resumes, item)
		}
		if len(result.Resumes) == limit {
			if i+1 < len(raw.Resumes) || raw.Next != nil {
				result.Next = &view.Cursor{CreatedAt: item.CreatedAt, ID: item.ID}
			}
			return result, nil
		}
	}
	result.Next = raw.Next
	return result, nil
}
