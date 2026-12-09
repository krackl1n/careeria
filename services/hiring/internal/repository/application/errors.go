package application

import (
	"context"

	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	"github.com/krackl1n/careeria/services/hiring/internal/repository"
)

var databaseErrors = postgres.ErrorMapping{
	NotFound:      domain.ErrNotFound,
	AlreadyExists: repository.ErrAlreadyExists,
	Conflict:      domain.ErrVersionConflict,
	Invalid:       repository.ErrInvalid,
	Canceled:      context.Canceled,
	Deadline:      context.DeadlineExceeded,
	Unavailable:   repository.ErrUnavailable,
}
