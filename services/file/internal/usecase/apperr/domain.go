package apperr

import (
	"context"
	"errors"
	"fmt"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
)

func Domain(operation string, err error) error {
	if err == nil {
		return nil
	}
	var existing *Error
	if errors.As(err, &existing) {
		return fmt.Errorf("%s: %w", operation, err)
	}
	cause := fmt.Errorf("%s: %w", operation, err)
	switch {
	case errors.Is(err, domain.ErrForbidden):
		return New(Forbidden, "file_forbidden", "service cannot perform this action", cause)
	case errors.Is(err, domain.ErrNotFound):
		return New(NotFound, "file_not_found", "file resource was not found", cause)
	case errors.Is(err, domain.ErrAlreadyExists), errors.Is(err, domain.ErrOperationReused):
		return New(AlreadyExists, "file_operation_conflict", "resource or operation already exists with different attributes", cause)
	case errors.Is(err, domain.ErrConflict), errors.Is(err, domain.ErrLeaseLost):
		return New(Aborted, "file_version_conflict", "resource version or cleanup lease has changed", cause)
	case errors.Is(err, domain.ErrInvalid):
		return New(InvalidArgument, "file_invalid_input", "invalid file data", cause)
	case errors.Is(err, domain.ErrState),
		errors.Is(err, domain.ErrExpired),
		errors.Is(err, domain.ErrObjectVersion),
		errors.Is(err, domain.ErrChecksIncomplete),
		errors.Is(err, domain.ErrContentRejected),
		errors.Is(err, domain.ErrRetained):
		return New(FailedPrecondition, "file_invalid_state", "file operation cannot proceed in its current state", cause)
	case errors.Is(err, context.Canceled):
		return New(Canceled, "file_canceled", "operation was canceled", cause)
	case errors.Is(err, context.DeadlineExceeded):
		return New(DeadlineExceeded, "file_deadline_exceeded", "operation deadline exceeded", cause)
	default:
		return New(Internal, "file_domain_failed", "file operation failed", cause)
	}
}

func Dependency(operation string, err error) error {
	if err == nil {
		return nil
	}
	var existing *Error
	if errors.As(err, &existing) {
		return fmt.Errorf("%s: %w", operation, err)
	}
	for _, known := range []error{
		domain.ErrNotFound,
		domain.ErrAlreadyExists,
		domain.ErrConflict,
		domain.ErrForbidden,
		domain.ErrOperationReused,
		domain.ErrLeaseLost,
		domain.ErrState,
		domain.ErrExpired,
		domain.ErrInvalid,
		domain.ErrRetained,
		domain.ErrObjectVersion,
		domain.ErrChecksIncomplete,
		domain.ErrContentRejected,
		context.Canceled,
		context.DeadlineExceeded,
	} {
		if errors.Is(err, known) {
			return Domain(operation, err)
		}
	}
	return New(Unavailable, "file_dependency_unavailable", "file dependency operation failed", fmt.Errorf("%s: %w", operation, err))
}
