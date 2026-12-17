package repository

import (
	"context"
	"errors"

	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/file/internal/domain"
)

var (
	ErrInvalid             = errors.New("invalid file persistence data")
	ErrUnavailable         = errors.New("file storage unavailable")
	ErrTransactionRequired = errors.New("file persistence operation requires a transaction")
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
