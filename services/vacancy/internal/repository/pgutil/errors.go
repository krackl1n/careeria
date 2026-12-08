package pgutil

import (
	"fmt"
	"log/slog"

	"github.com/krackl1n/careeria/apperr"
	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
	"github.com/krackl1n/careeria/services/vacancy/internal/repository"
)

func Error(operation string, err error) error {
	if err == nil {
		return nil
	}
	if _, ok := apperr.As(err); ok {
		return fmt.Errorf("%s: %w", operation, err)
	}

	switch postgres.ClassifyError(err) {
	case postgres.ErrorCanceled:
		return apperr.New(apperr.TypeCanceled, "vacancy_storage_canceled", operation+": storage operation canceled", nil)
	case postgres.ErrorDeadline:
		return apperr.New(apperr.TypeDeadlineExceeded, "vacancy_storage_deadline", operation+": storage deadline exceeded", nil)

	case postgres.ErrorNotFound:
		return fmt.Errorf("%s: %w", operation, domain.ErrNotFound)
	case postgres.ErrorAlreadyExists:
		return fmt.Errorf("%s: %w", operation, domain.ErrConflict)
	case postgres.ErrorSerialization:
		return fmt.Errorf("%s: %w", operation, domain.ErrVersionConflict)
	case postgres.ErrorReference, postgres.ErrorConstraint:
		return fmt.Errorf("%s: %w", operation, domain.ErrInvalidVacancy)
	}

	slog.Error("repository operation failed", "operation", operation, "error", err)
	return fmt.Errorf("%s: %w", operation, repository.ErrUnavailable)
}
