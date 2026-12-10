package apperr

import (
	"errors"
	"fmt"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
)

func Domain(operation string, err error) error {
	if err == nil {
		return nil
	}
	cause := fmt.Errorf("%s: %w", operation, err)
	switch {
	case errors.Is(err, domain.ErrForbidden):
		return New(Forbidden, "company_forbidden", "actor cannot perform this action", cause)
	case errors.Is(err, domain.ErrVersionConflict):
		return New(Aborted, "company_version_conflict", "resource version has changed", cause)
	case errors.Is(err, domain.ErrNotFound):
		return New(NotFound, "company_not_found", "resource was not found", cause)
	case errors.Is(err, domain.ErrAlreadyExists):
		return New(AlreadyExists, "company_already_exists", "resource already exists", cause)
	case errors.Is(err, domain.ErrInvalid):
		return New(InvalidArgument, "company_invalid_input", "invalid company data", cause)
	case errors.Is(err, domain.ErrLastOwner):
		return New(FailedPrecondition, "company_last_owner", "company must retain an active owner", cause)
	case errors.Is(err, domain.ErrStaleVerification):
		return New(
			FailedPrecondition,
			"company_stale_verification",
			"verification no longer matches company data",
			cause,
		)
	case errors.Is(err, domain.ErrExpired):
		return New(FailedPrecondition, "company_invitation_expired", "invitation has expired", cause)
	case errors.Is(err, domain.ErrState), errors.Is(err, domain.ErrOwnershipGrantRequired), errors.Is(err, domain.ErrNotExpired):
		return New(
			FailedPrecondition,
			"company_invalid_state",
			"operation is not allowed in the current state",
			cause,
		)
	default:
		return New(Internal, "company_domain_failed", "company operation failed", cause)
	}
}
