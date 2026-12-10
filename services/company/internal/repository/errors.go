package repository

import (
	"context"
	"errors"

	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/company/internal/domain"
)

var (
	ErrNotFound            = domain.ErrNotFound
	ErrAlreadyExists       = domain.ErrAlreadyExists
	ErrInvalid             = errors.New("invalid company persistence data")
	ErrUnavailable         = errors.New("company storage unavailable")
	ErrTransactionRequired = errors.New("company operation requires a transaction")
)

var Errors = postgres.ErrorMapping{
	NotFound:      ErrNotFound,
	AlreadyExists: ErrAlreadyExists,
	Conflict:      domain.ErrVersionConflict,
	Invalid:       ErrInvalid,
	Canceled:      context.Canceled,
	Deadline:      context.DeadlineExceeded,
	Unavailable:   ErrUnavailable,
}
