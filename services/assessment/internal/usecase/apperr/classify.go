package apperr

import (
	"context"
	"errors"
	"fmt"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
)

func Domain(operation string, err error) error {
	return classify(operation, err, Internal)
}

func Dependency(operation string, err error) error {
	return classify(operation, err, Unavailable)
}

func classify(operation string, err error, fallback Kind) error {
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
		return New(Forbidden, "assessment_forbidden", "actor cannot perform this action", cause)
	case errors.Is(err, domain.ErrNotFound), errors.Is(err, domain.ErrScope):
		return New(NotFound, "assessment_not_found", "assessment resource was not found", cause)
	case errors.Is(err, domain.ErrVersionConflict), errors.Is(err, domain.ErrLeaseLost):
		return New(Aborted, "assessment_version_conflict", "assessment version or lease has changed", cause)
	case errors.Is(err, domain.ErrAlreadyExists):
		return New(AlreadyExists, "assessment_already_exists", "assessment resource already exists", cause)
	case errors.Is(err, domain.ErrInvalid), errors.Is(err, domain.ErrUnsupportedLanguage):
		return New(InvalidArgument, "assessment_invalid_input", "invalid assessment attributes", cause)
	case errors.Is(err, domain.ErrExpired):
		return New(FailedPrecondition, "assessment_expired", "assessment deadline has been reached", cause)
	case errors.Is(err, domain.ErrNotReady):
		return New(FailedPrecondition, "assessment_not_ready", "assessment inputs are not ready", cause)
	case errors.Is(err, domain.ErrUnsupportedAlgorithm):
		return New(FailedPrecondition, "assessment_algorithm_unsupported", "assessment scoring algorithm is not supported", cause)
	case errors.Is(err, domain.ErrState),
		errors.Is(err, domain.ErrImmutable),
		errors.Is(err, domain.ErrNotPublished),
		errors.Is(err, domain.ErrNotExpired),
		errors.Is(err, domain.ErrOperationMismatch),
		errors.Is(err, domain.ErrResultConflict),
		errors.Is(err, domain.ErrReviewerNotAssigned):
		return New(FailedPrecondition, "assessment_invalid_state", "operation cannot proceed in its current state", cause)
	case errors.Is(err, context.Canceled):
		return New(Canceled, "assessment_canceled", "operation was canceled", cause)
	case errors.Is(err, context.DeadlineExceeded):
		return New(DeadlineExceeded, "assessment_deadline", "operation deadline exceeded", cause)
	case fallback == Unavailable:
		return New(Unavailable, "assessment_dependency_unavailable", "assessment dependency is unavailable", cause)
	default:
		return New(Internal, "assessment_failed", "assessment operation failed", cause)
	}
}
