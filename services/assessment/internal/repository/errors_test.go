package repository_test

import (
	"context"
	"testing"

	pgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func TestErrorTranslation(t *testing.T) {
	for _, tc := range []struct {
		name         string
		source, want error
	}{
		{name: "not found", source: pgx.ErrNoRows, want: domain.ErrNotFound},
		{name: "duplicate", source: &pgconn.PgError{Code: "23505"}, want: domain.ErrAlreadyExists},
		{name: "reference", source: &pgconn.PgError{Code: "23503"}, want: repository.ErrInvalid},
		{name: "constraint", source: &pgconn.PgError{Code: "23514"}, want: repository.ErrInvalid},
		{name: "serialization", source: &pgconn.PgError{Code: "40001"}, want: domain.ErrVersionConflict},
		{name: "deadlock", source: &pgconn.PgError{Code: "40P01"}, want: domain.ErrVersionConflict},
		{name: "canceled", source: context.Canceled, want: context.Canceled},
		{name: "deadline", source: context.DeadlineExceeded, want: context.DeadlineExceeded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			requireError(t, repository.Errors.Translate("assessment operation", tc.source), tc.want)
		})
	}
}
