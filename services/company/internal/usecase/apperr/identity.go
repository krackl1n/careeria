package apperr

import (
	"context"
	"errors"
	"fmt"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
)

func IdentityDirectory(operation string, err error) error {
	if err == nil {
		return nil
	}
	cause := fmt.Errorf("%s: %w", operation, err)
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return New(NotFound, "company_invitee_not_found", "invitation recipient is not an active identity", cause)
	case errors.Is(err, domain.ErrInvalid):
		return New(InvalidArgument, "company_invitee_invalid", "invitation recipient is invalid", cause)
	case errors.Is(err, domain.ErrState):
		return New(FailedPrecondition, "company_invitee_inactive", "invitation recipient is not active", cause)
	case errors.Is(err, context.Canceled):
		return New(Canceled, "company_identity_lookup_canceled", "identity lookup was canceled", cause)
	case errors.Is(err, context.DeadlineExceeded):
		return New(DeadlineExceeded, "company_identity_lookup_timeout", "identity lookup timed out", cause)
	default:
		return New(Unavailable, "company_identity_directory_unavailable", "identity directory is unavailable", cause)
	}
}
