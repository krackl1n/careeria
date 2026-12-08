package pgutil

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/readmodel"
)

func Page(limit int, cursor *view.Cursor) error {
	if limit < 1 || limit > 100 {
		return apperr.Wrap("pgutil.Page", domain.ErrInvalid)
	}

	if cursor != nil && (cursor.ID == uuid.Nil || cursor.CreatedAt.IsZero()) {
		return apperr.Wrap("pgutil.Page", domain.ErrInvalid)
	}

	return nil
}
