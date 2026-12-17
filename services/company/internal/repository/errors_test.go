package repository_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	pgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	"github.com/krackl1n/careeria/services/company/internal/repository"
)

func TestErrorsTranslate(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input error
		want  error
	}{
		{name: "success"},
		{name: "not found", input: pgx.ErrNoRows, want: repository.ErrNotFound},
		{
			name:  "duplicate",
			input: &pgconn.PgError{Code: "23505", Detail: "private SQL detail"},
			want:  repository.ErrAlreadyExists,
		},
		{name: "foreign key", input: &pgconn.PgError{Code: "23503"}, want: repository.ErrInvalid},
		{name: "constraint", input: &pgconn.PgError{Code: "23514"}, want: repository.ErrInvalid},
		{name: "serialization", input: &pgconn.PgError{Code: "40001"}, want: domain.ErrVersionConflict},
		{name: "deadlock", input: &pgconn.PgError{Code: "40P01"}, want: domain.ErrVersionConflict},
		{name: "canceled", input: context.Canceled, want: context.Canceled},
		{name: "deadline", input: context.DeadlineExceeded, want: context.DeadlineExceeded},
		{name: "unknown", input: errors.New("private connection detail"), want: repository.ErrUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := tc.input
			if input != nil {
				input = fmt.Errorf("driver operation: %w", input)
			}
			got := repository.Errors.Translate("test operation", input)
			if !errors.Is(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
			var pg *pgconn.PgError
			if errors.As(got, &pg) {
				t.Fatalf("driver error escaped: %v", got)
			}
		})
	}
}
