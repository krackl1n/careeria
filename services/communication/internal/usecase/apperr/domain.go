package apperr

import (
	"context"
	"errors"
	"fmt"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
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
		return New(Forbidden, "communication_forbidden", "actor cannot perform this action", cause)
	case errors.Is(err, domain.ErrNotFound), errors.Is(err, domain.ErrBeforeMembership):
		return New(NotFound, "communication_not_found", "communication resource was not found", cause)
	case errors.Is(err, domain.ErrAlreadyExists), errors.Is(err, domain.ErrOperationReused):
		return New(
			AlreadyExists,
			"communication_operation_conflict",
			"operation key or resource already exists with different attributes",
			cause,
		)
	case errors.Is(err, domain.ErrConflict), errors.Is(err, domain.ErrLeaseLost):
		return New(Aborted, "communication_version_conflict", "resource version or lease has changed", cause)
	case errors.Is(err, domain.ErrInvalid), errors.Is(err, domain.ErrLimit):
		return New(InvalidArgument, "communication_invalid_input", "invalid communication data or limits", cause)
	case errors.Is(err, domain.ErrState), errors.Is(err, domain.ErrDirectComposition), errors.Is(err, domain.ErrParticipantRemoved), errors.Is(err, domain.ErrLastOwner), errors.Is(err, domain.ErrEditExpired), errors.Is(err, domain.ErrAttachmentsPending):
		return New(FailedPrecondition, "communication_invalid_state", "operation cannot proceed in its current state", cause)
	case errors.Is(err, context.Canceled):
		return New(Canceled, "communication_canceled", "operation was canceled", cause)
	case errors.Is(err, context.DeadlineExceeded):
		return New(DeadlineExceeded, "communication_deadline", "operation deadline exceeded", cause)
	default:
		return New(Internal, "communication_failed", "communication operation failed", cause)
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
		domain.ErrForbidden,
		domain.ErrNotFound,
		domain.ErrAlreadyExists,
		domain.ErrOperationReused,
		domain.ErrConflict,
		domain.ErrLeaseLost,
		domain.ErrInvalid,
		domain.ErrLimit,
		domain.ErrState,
		domain.ErrDirectComposition,
		domain.ErrParticipantRemoved,
		domain.ErrLastOwner,
		domain.ErrBeforeMembership,
		domain.ErrEditExpired,
		domain.ErrAttachmentsPending,
		context.Canceled,
		context.DeadlineExceeded,
	} {
		if errors.Is(err, known) {
			return Domain(operation, err)
		}
	}

	return New(
		Unavailable,
		"communication_dependency_unavailable",
		"communication dependency is unavailable",
		fmt.Errorf("%s: %w", operation, err),
	)
}

func Access(operation string, err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, domain.ErrForbidden) || errors.Is(err, domain.ErrBeforeMembership) || errors.Is(err, domain.ErrNotFound) {
		return New(
			NotFound,
			"communication_not_found",
			"communication resource was not found",
			fmt.Errorf("%s: %w", operation, err),
		)
	}

	return Dependency(operation, err)
}
