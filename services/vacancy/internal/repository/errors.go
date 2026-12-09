package repository

import (
	"github.com/krackl1n/careeria/apperr"
	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
)

var ErrUnavailable = apperr.New(apperr.TypeUnavailable, "vacancy_storage_unavailable", "storage unavailable", nil)
var ErrTransactionRequired = apperr.New(apperr.TypeInternal, "vacancy_storage_transaction_required", "repository operation requires transaction", nil)

var Errors = postgres.ErrorMapping{
	NotFound:      domain.ErrNotFound,
	AlreadyExists: domain.ErrConflict,
	Conflict:      domain.ErrVersionConflict,
	Invalid:       domain.ErrInvalidVacancy,
	Canceled:      apperr.New(apperr.TypeCanceled, "vacancy_storage_canceled", "storage operation canceled", nil),
	Deadline:      apperr.New(apperr.TypeDeadlineExceeded, "vacancy_storage_deadline", "storage deadline exceeded", nil),
	Unavailable:   ErrUnavailable,
}
