package candidatequery

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/access"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
)

func (s *Service) readableProfile(ctx context.Context, actor, candidate uuid.UUID) (bool, error) {
	if actor == uuid.Nil {
		return false, domain.ErrUnauthenticated
	}
	p, err := s.deps.Profiles.Get(ctx, candidate)
	if err != nil {
		return false, err
	}
	ps := p.Snapshot()
	if ps.IdentityID == actor {
		return true, nil
	}
	if ps.Lifecycle != profile.Active || ps.Visibility != profile.Recruiters {
		return false, domain.ErrNotFound
	}
	allowed, err := s.check(ctx, actor, candidate, uuid.Nil, access.ViewProfile)
	if err != nil {
		return false, err
	}
	if !allowed {
		return false, domain.ErrNotFound
	}
	return false, nil
}
