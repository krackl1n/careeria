package pgutil

import (
	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/candidateview"
)

func Page(limit int, cursor *view.Cursor) error {
	if limit < 1 || limit > 100 {
		return domain.ErrInvalid
	}
	if cursor != nil && (cursor.ID == uuid.Nil || cursor.CreatedAt.IsZero()) {
		return domain.ErrInvalid
	}
	return nil
}
