package postgres

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"testing"
)

func TestClassifyError(t *testing.T) {
	for _, tt := range []struct {
		name   string
		source error
		want   ErrorKind
	}{
		{"missing", pgx.ErrNoRows, ErrorNotFound},
		{"wrapped unique", fmt.Errorf("insert: %w", &pgconn.PgError{Code: "23505"}), ErrorAlreadyExists},
		{"reference", &pgconn.PgError{Code: "23503"}, ErrorReference},
		{"constraint", &pgconn.PgError{Code: "23514"}, ErrorConstraint},
		{"serialization", &pgconn.PgError{Code: "40001"}, ErrorSerialization},
		{"deadlock", &pgconn.PgError{Code: "40P01"}, ErrorSerialization},
		{"canceled", context.Canceled, ErrorCanceled},
		{"deadline", context.DeadlineExceeded, ErrorDeadline},
		{"unknown", errors.New("driver failed"), ErrorUnknown},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if result := ClassifyError(tt.source); result != tt.want {
				t.Fatalf("got %v, want %v", result, tt.want)
			}
		})
	}
}
