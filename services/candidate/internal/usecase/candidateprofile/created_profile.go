package candidateprofile

import (
	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
)

func (s *Service) createdProfile(p *profile.Profile, actor uuid.UUID, stored, hash string) (*profile.Profile, error) {
	if p.Snapshot().IdentityID != actor {
		return nil, domain.ErrNotFound
	}
	if stored != hash {
		return nil, domain.ErrIdempotencyConflict
	}
	return p, nil
}
