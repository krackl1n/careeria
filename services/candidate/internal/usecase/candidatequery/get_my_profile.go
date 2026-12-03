package candidatequery

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/candidateview"
)

func (s *Service) GetMyProfile(ctx context.Context, actor uuid.UUID) (view.OwnProfile, error) {
	if actor == uuid.Nil {
		return view.OwnProfile{}, domain.ErrUnauthenticated
	}
	return s.deps.Reader.GetOwn(ctx, actor)
}
