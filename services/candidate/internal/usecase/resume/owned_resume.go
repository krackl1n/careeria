package resume

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
	resumedom "github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
)

func (s *Service) ownedResume(ctx context.Context, target command.Target, id uuid.UUID) (*resumedom.Resume, error) {
	if _, err := s.deps.Core.OwnedProfile(ctx, target.ActorID, target.CandidateID); err != nil {
		return nil, err
	}
	r, err := s.deps.Resumes.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if r.Snapshot().CandidateID != target.CandidateID {
		return nil, domain.ErrNotFound
	}
	return r, nil
}
