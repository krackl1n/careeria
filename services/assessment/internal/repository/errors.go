package repository

import (
	"context"
	"errors"

	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
)

var (
	ErrInvalid             = errors.New("invalid assessment persistence data")
	ErrUnavailable         = errors.New("assessment storage unavailable")
	ErrTransactionRequired = errors.New("assessment persistence operation requires a transaction")
)

var Errors = postgres.ErrorMapping{
	NotFound:      domain.ErrNotFound,
	AlreadyExists: domain.ErrAlreadyExists,
	Conflict:      domain.ErrVersionConflict,
	Invalid:       ErrInvalid,
	Canceled:      context.Canceled,
	Deadline:      context.DeadlineExceeded,
	Unavailable:   ErrUnavailable,
}
