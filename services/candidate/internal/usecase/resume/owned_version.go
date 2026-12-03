package resume

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	resumedom "github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
)

func (s *Service) ownedVersion(ctx context.Context, target dto.Target, id uuid.UUID) (*resumeversion.Version, *resumedom.Resume, error) {
	if target.ActorID == uuid.Nil {
		return nil, nil, domain.ErrUnauthenticated
	}

	v, err := s.deps.Versions.Get(ctx, id)
	if err != nil {
		return nil, nil, err
	}

	r, err := s.ownedResume(ctx, target, v.ResumeID)
	if err != nil {
		return nil, nil, err
	}

	return v, r, nil
}
