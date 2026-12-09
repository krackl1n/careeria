package candidatequery

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/readmodel"
)

func (s *Service) GetCandidateProfile(ctx context.Context, actor, id uuid.UUID) (view.Document, error) {
	if actor == uuid.Nil {
		return view.Document{}, apperr.Wrap("candidatequery.GetCandidateProfile", domain.ErrUnauthenticated)
	}

	document, err := read(ctx, s.deps.Transactions, func(ctx context.Context) (view.Document, error) { return s.deps.Reader.GetDiscoverable(ctx, id) })
	if err != nil {
		return view.Document{}, apperr.Wrap("candidatequery.GetCandidateProfile", err)
	}

	allowed, err := s.deps.Access.Check(ctx, actor, id, uuid.Nil, profile.ViewProfile)
	if err != nil {
		return view.Document{}, apperr.Wrap("candidatequery.GetCandidateProfile", err)
	}

	if !allowed {
		return view.Document{}, apperr.Wrap("candidatequery.GetCandidateProfile", domain.ErrNotFound)
	}

	return document, nil
}
