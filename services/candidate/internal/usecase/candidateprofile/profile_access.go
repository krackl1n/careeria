package candidateprofile

import (
	"context"
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
)

func (s *Service) now() time.Time { return s.deps.Clock.Now().UTC().Truncate(time.Microsecond) }

func (s *Service) ownedProfile(ctx context.Context, actor, id uuid.UUID) (*profile.Profile, error) {
	if actor == uuid.Nil {
		return nil, domain.ErrUnauthenticated
	}

	if id == uuid.Nil {
		return nil, domain.ErrInvalid
	}

	p, err := s.deps.Profiles.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	if p.IdentityID != actor {
		return nil, domain.ErrNotFound
	}

	return p, nil
}

func (s *Service) guardProfile(ctx context.Context, t dto.Target) (int64, error) {
	p, err := s.ownedProfile(ctx, t.ActorID, t.CandidateID)
	if err != nil {
		return 0, err
	}

	if p.Lifecycle != profile.Active {
		return 0, domain.ErrState
	}

	return s.deps.Profiles.GuardActive(ctx, t.CandidateID, t.ActorID, t.ExpectedProfileVersion, s.now())
}
