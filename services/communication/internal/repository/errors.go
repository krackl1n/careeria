package repository

import (
	"context"
	"errors"

	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
)

var (
	ErrInvalid             = errors.New("invalid communication persistence data")
	ErrUnavailable         = errors.New("communication storage unavailable")
	ErrTransactionRequired = errors.New("communication persistence operation requires a transaction")
)
var Errors = postgres.ErrorMapping{
	NotFound:      domain.ErrNotFound,
	AlreadyExists: domain.ErrAlreadyExists,
	Conflict:      domain.ErrConflict,
	Invalid:       ErrInvalid,
	Unavailable:   ErrUnavailable,
	Canceled:      context.Canceled,
	Deadline:      context.DeadlineExceeded,
}
