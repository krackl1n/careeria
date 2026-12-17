package repository

import (
	"context"
	"errors"

	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/notification/internal/domain"
)

var ErrUnavailable = errors.New("notification storage unavailable")
var ErrInvalid = errors.New("invalid notification persistence data")
var ErrTransactionRequired = errors.New("notification persistence operation requires a transaction")
var Errors = postgres.ErrorMapping{
	NotFound:      domain.ErrNotFound,
	AlreadyExists: domain.ErrAlreadyExists,
	Conflict:      domain.ErrConflict,
	Invalid:       ErrInvalid,
	Canceled:      context.Canceled,
	Deadline:      context.DeadlineExceeded,
	Unavailable:   ErrUnavailable,
}
