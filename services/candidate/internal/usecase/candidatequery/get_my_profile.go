package candidatequery

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/readmodel"
)

func (s *Service) GetMyProfile(ctx context.Context, actor uuid.UUID) (view.OwnProfile, error) {
	if actor == uuid.Nil {
		return view.OwnProfile{}, apperr.Wrap("candidatequery.GetMyProfile", domain.ErrUnauthenticated)
	}

	return read(ctx, s.deps.Transactions, func(ctx context.Context) (view.OwnProfile, error) { return s.deps.Reader.GetOwn(ctx, actor) })
}
