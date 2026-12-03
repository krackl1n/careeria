package candidatequery

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/access"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/candidateview"
)

func (s *Service) GetCandidateProfile(ctx context.Context, actor, id uuid.UUID) (view.Document, error) {
	if actor == uuid.Nil {
		return view.Document{}, domain.ErrUnauthenticated
	}
	document, err := s.deps.Reader.GetDiscoverable(ctx, id)
	if err != nil {
		return view.Document{}, err
	}
	allowed, err := s.check(ctx, actor, id, uuid.Nil, access.ViewProfile)
	if err != nil {
		return view.Document{}, err
	}
	if !allowed {
		return view.Document{}, domain.ErrNotFound
	}
	return document, nil
}
