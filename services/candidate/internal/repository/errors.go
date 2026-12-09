package repository

import (
	"github.com/krackl1n/careeria/apperr"
	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
)

var ErrUnavailable = apperr.New(apperr.TypeUnavailable, "candidate_storage_unavailable", "storage unavailable", nil)

var Errors = postgres.ErrorMapping{
	NotFound:      domain.ErrNotFound,
	AlreadyExists: domain.ErrAlreadyExists,
	Conflict:      domain.ErrConflict,
	Invalid:       domain.ErrInvalid,
	Canceled:      apperr.New(apperr.TypeCanceled, "candidate_storage_canceled", "storage operation canceled", nil),
	Deadline:      apperr.New(apperr.TypeDeadlineExceeded, "candidate_storage_deadline", "storage deadline exceeded", nil),
	Unavailable:   ErrUnavailable,
}
