package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestErrorMappingTranslate(t *testing.T) {
	missing, duplicate, conflict, invalid, canceled, deadline, unavailable := errors.New("missing"), errors.New("duplicate"), errors.New("conflict"), errors.New("invalid"), errors.New("canceled"), errors.New("deadline"), errors.New("unavailable")
	mapping := ErrorMapping{NotFound: missing, AlreadyExists: duplicate, Conflict: conflict, Invalid: invalid, Canceled: canceled, Deadline: deadline, Unavailable: unavailable}
	for _, tc := range []struct {
		name         string
		source, want error
	}{
		{"success", nil, nil}, {"no row", pgx.ErrNoRows, missing},
		{"unique", &pgconn.PgError{Code: "23505", Message: "private database detail"}, duplicate},
		{"foreign key", &pgconn.PgError{Code: "23503", Message: "private database detail"}, invalid},
		{"check constraint", &pgconn.PgError{Code: "23514", Message: "private database detail"}, invalid},
		{"serialization", &pgconn.PgError{Code: "40001", Message: "private database detail"}, conflict},
		{"deadlock", &pgconn.PgError{Code: "40P01", Message: "private database detail"}, conflict},
		{"cancel", context.Canceled, canceled}, {"deadline", context.DeadlineExceeded, deadline},
		{"unknown postgres", &pgconn.PgError{Code: "42P01", Message: "private database detail"}, unavailable},
		{"driver failure", errors.New("private database detail"), unavailable},
		{"translated", fmt.Errorf("previous operation: %w", duplicate), duplicate},
		{"translated and raw driver", errors.Join(duplicate, &pgconn.PgError{Code: "42P01", Message: "private database detail"}), duplicate},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := mapping.Translate("create aggregate", tc.source)
			if !errors.Is(got, tc.want) {
				t.Fatalf("error=%v, want %v", got, tc.want)
			}
			if got == nil {
				return
			}
			var raw *pgconn.PgError
			if errors.As(got, &raw) || errors.Is(got, pgx.ErrNoRows) || strings.Contains(got.Error(), "private database detail") {
				t.Fatal("database implementation leaked through mapping")
			}
			if !strings.Contains(got.Error(), "create aggregate") {
				t.Fatal("operation context lost")
			}
		})
	}
}
