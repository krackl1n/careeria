package resume

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	resumedom "github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
)

func (s *Service) ownedResume(ctx context.Context, target dto.Target, id uuid.UUID) (*resumedom.Resume, error) {
	if _, err := s.ownedProfile(ctx, target.ActorID, target.CandidateID); err != nil {
		return nil, err
	}

	r, err := s.deps.Resumes.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	if r.CandidateID != target.CandidateID {
		return nil, domain.ErrNotFound
	}

	return r, nil
}
