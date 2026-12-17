package rpcclient

import (
	"context"
	"errors"
	"fmt"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
)

func Error(operation string, err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, context.Canceled) {
		return fmt.Errorf("%s: %w", operation, context.Canceled)
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%s: %w", operation, context.DeadlineExceeded)
	}
	var cause error
	switch status.Code(err) {
	case codes.NotFound:
		cause = domain.ErrNotFound
	case codes.PermissionDenied:
		cause = domain.ErrForbidden
	case codes.InvalidArgument:
		cause = domain.ErrInvalid
	case codes.FailedPrecondition:
		cause = domain.ErrState
	case codes.Aborted:
		cause = domain.ErrVersionConflict
	case codes.AlreadyExists:
		cause = domain.ErrAlreadyExists
	case codes.Canceled:
		cause = context.Canceled
	case codes.DeadlineExceeded:
		cause = context.DeadlineExceeded
	default:
		return fmt.Errorf("%s: dependency RPC failed (%s)", operation, status.Code(err))
	}
	return fmt.Errorf("%s: %w", operation, cause)
}
