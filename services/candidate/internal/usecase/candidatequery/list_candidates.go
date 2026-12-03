package candidatequery

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/access"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/candidateview"
)

// Cursor encoding/binding to actor and query belongs to the transport converter.
// This use case checks at most 101 permissions, with continuation after the last examined row.
func (s *Service) ListDiscoverableCandidates(ctx context.Context, actor uuid.UUID, limit int, cursor *view.Cursor) (view.Page, error) {
	if limit < 1 || limit > 100 {
		return view.Page{}, domain.ErrInvalid
	}
	allowed, err := s.check(ctx, actor, uuid.Nil, uuid.Nil, access.Search)
	if err != nil {
		return view.Page{}, err
	}
	if !allowed {
		return view.Page{}, domain.ErrNotFound
	}
	raw, err := s.deps.Reader.ScanDiscoverable(ctx, 100, cursor)
	if err != nil {
		return view.Page{}, err
	}
	result := view.Page{Candidates: []view.Card{}}
	for i, item := range raw.Candidates {
		allowed, err := s.check(ctx, actor, item.CandidateID, uuid.Nil, access.ViewProfile)
		if err != nil {
			return view.Page{}, err
		}
		if allowed {
			result.Candidates = append(result.Candidates, item)
		}
		if len(result.Candidates) == limit {
			if i+1 < len(raw.Candidates) || raw.Next != nil {
				result.Next = &view.Cursor{CreatedAt: item.CreatedAt, ID: item.CandidateID}
			}
			return result, nil
		}
	}
	result.Next = raw.Next
	return result, nil
}
