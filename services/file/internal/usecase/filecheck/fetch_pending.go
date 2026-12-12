package filecheck

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/file/internal/usecase/apperr"
)

func (s *Service) FetchPending(ctx context.Context, cutoff time.Time, limit int) ([]uuid.UUID, error) {
	ids, err := s.sessions.ListChecking(ctx, cutoff, limit)
	if err != nil {
		return nil, apperr.Dependency("fetch pending file checks", err)
	}
	return ids, nil
}
