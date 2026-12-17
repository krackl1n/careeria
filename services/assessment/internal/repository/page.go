package repository

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
)

func ValidatePage(limit int, cursor *readmodel.TimeCursor) error {
	if limit < 1 || limit > 100 {
		return fmt.Errorf("page size: %w", ErrInvalid)
	}

	if cursor != nil && (cursor.ID == uuid.Nil || cursor.CreatedAt.IsZero()) {
		return fmt.Errorf("page cursor: %w", ErrInvalid)
	}

	return nil
}
