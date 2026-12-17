package apperr

import (
	"context"
	"errors"
	"fmt"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain"
)

func Wrap(operation string, err error) error {
	if err == nil {
		return nil
	}
	var existing *Error
	if errors.As(err, &existing) {
		return fmt.Errorf("%s: %w", operation, err)
	}
	kind, code, message := Unavailable, "notification_dependency_unavailable", "notification dependency is unavailable"
	switch {
	case errors.Is(err, context.Canceled):
		kind, code, message = Canceled, "notification_canceled", "request was canceled"
	case errors.Is(err, context.DeadlineExceeded):
		kind, code, message = DeadlineExceeded, "notification_deadline", "request deadline exceeded"
	case errors.Is(err, domain.ErrForbidden):
		kind, code, message = Forbidden, "notification_forbidden", "notification operation is not allowed"
	case errors.Is(err, domain.ErrNotFound):
		kind, code, message = NotFound, "notification_not_found", "notification resource was not found"
	case errors.Is(err, domain.ErrAlreadyExists):
		kind, code, message = AlreadyExists, "notification_key_reused", "operation key was used with different attributes"
	case errors.Is(err, domain.ErrConflict), errors.Is(err, domain.ErrLeaseLost):
		kind, code, message = Aborted, "notification_conflict", "notification version or delivery lease has changed"
	case errors.Is(err, domain.ErrState), errors.Is(err, domain.ErrUnsupportedChannel), errors.Is(err, domain.ErrEmailUnavailable):
		kind, code, message = FailedPrecondition, "notification_state", "notification operation is unavailable in this state or channel"
	case errors.Is(err, domain.ErrInvalid), errors.Is(err, domain.ErrLimit):
		kind, code, message = InvalidArgument, "notification_invalid", "invalid notification attributes"
	}
	return New(kind, code, message, fmt.Errorf("%s: %w", operation, err))
}
