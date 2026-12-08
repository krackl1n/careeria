package candidatequery

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/readmodel"
)

func (s *Service) ListDiscoverableCandidates(ctx context.Context, actor uuid.UUID, limit int, cursor *view.Cursor) (view.Page, error) {
	if limit < 1 || limit > 100 {
		return view.Page{}, apperr.Wrap("candidatequery.ListDiscoverableCandidates", domain.ErrInvalid)
	}

	allowed, err := s.deps.Access.Check(ctx, actor, uuid.Nil, uuid.Nil, profile.Search)
	if err != nil {
		return view.Page{}, apperr.Wrap("candidatequery.ListDiscoverableCandidates", err)
	}

	if !allowed {
		return view.Page{}, apperr.Wrap("candidatequery.ListDiscoverableCandidates", domain.ErrNotFound)
	}

	raw, err := read(ctx, s.deps.Transactions, func(ctx context.Context) (view.Page, error) { return s.deps.Reader.ScanDiscoverable(ctx, 100, cursor) })
	if err != nil {
		return view.Page{}, apperr.Wrap("candidatequery.ListDiscoverableCandidates", err)
	}

	result := view.Page{Candidates: []view.Card{}}
	for i, item := range raw.Candidates {
		allowed, err := s.deps.Access.Check(ctx, actor, item.CandidateID, uuid.Nil, profile.ViewProfile)
		if err != nil {
			return view.Page{}, apperr.Wrap("candidatequery.ListDiscoverableCandidates", err)
		}

		if allowed {
			result.Candidates = append(result.Candidates, item)
		}

		if len(result.Candidates) == limit {
			if i+1 < len(raw.Candidates) || raw.Next != nil {
				result.Next = &view.Cursor{
					CreatedAt: item.CreatedAt,
					ID:        item.CandidateID,
				}
			}

			return result, nil
		}
	}

	result.Next = raw.Next
	return result, nil
}
