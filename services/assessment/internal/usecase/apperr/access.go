package apperr

import (
	"errors"
	"fmt"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
)

func Access(operation string, err error) error {
	if errors.Is(err, domain.ErrForbidden) || errors.Is(err, domain.ErrScope) || errors.Is(err, domain.ErrNotFound) {
		return New(NotFound, "assessment_not_found", "assessment resource was not found", fmt.Errorf("%s: %w", operation, err))
	}

	return Dependency(operation, err)
}
