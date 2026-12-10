package apperr

import (
	"context"
	"errors"
	"fmt"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
)

func Persistence(operation string, err error) error {
	if err == nil {
		return nil
	}

	var existing *Error
	if errors.As(err, &existing) {
		return fmt.Errorf("%s: %w", operation, err)
	}
	switch {
	case errors.Is(err, domain.ErrNotFound), errors.Is(err, domain.ErrAlreadyExists), errors.Is(err, domain.ErrVersionConflict):
		return Domain(operation, err)
	case errors.Is(err, context.Canceled):
		return New(Canceled, "company_canceled", "operation was canceled", fmt.Errorf("%s: %w", operation, err))
	case errors.Is(err, context.DeadlineExceeded):
		return New(
			DeadlineExceeded,
			"company_deadline_exceeded",
			"operation deadline exceeded",
			fmt.Errorf("%s: %w", operation, err),
		)
	default:
		return New(
			Unavailable,
			"company_storage_unavailable",
			"company storage operation failed",
			fmt.Errorf("%s: %w", operation, err),
		)
	}
}
