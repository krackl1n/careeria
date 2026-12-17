package apperr

import (
	"context"
	"errors"
	"fmt"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
)

func Authorization(operation string, err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return Persistence(operation, err)
	}

	if errors.Is(err, domain.ErrForbidden) {
		return Domain(operation, err)
	}

	return New(
		Unavailable,
		"company_authorization_unavailable",
		"authorization could not be checked",
		fmt.Errorf("%s: %w", operation, err),
	)
}
