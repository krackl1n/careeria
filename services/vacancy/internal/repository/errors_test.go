package repository_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/krackl1n/careeria/apperr"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
	"github.com/krackl1n/careeria/services/vacancy/internal/repository"
)

func TestErrorMappingTranslate(t *testing.T) {
	for _, tt := range []struct {
		name   string
		source error
		want   error
	}{
		{
			"success",
			nil,
			nil,
		},
		{
			"missing row",
			pgx.ErrNoRows,
			domain.ErrNotFound,
		},
		{
			"duplicate",
			&pgconn.PgError{
				Code:    "23505",
				Message: "private database details",
			},
			domain.ErrConflict,
		},
		{
			"invalid reference",
			&pgconn.PgError{
				Code:    "23503",
				Message: "private database details",
			},
			domain.ErrInvalidVacancy,
		},
		{
			"serialization conflict",
			&pgconn.PgError{
				Code:    "40001",
				Message: "private database details",
			},
			domain.ErrVersionConflict,
		},
		{
			"unknown database failure",
			&pgconn.PgError{
				Code:    "42P01",
				Message: "private database details",
			},
			repository.ErrUnavailable,
		},
		{
			"driver failure",
			errors.New("private database details"),
			repository.ErrUnavailable,
		},
		{
			"wrapped database failure",
			fmt.Errorf("driver: %w", &pgconn.PgError{
				Code:    "42P01",
				Message: "private database details",
			}),
			repository.ErrUnavailable,
		},
		{
			"already translated",
			fmt.Errorf("previous operation: %w", repository.ErrUnavailable),
			repository.ErrUnavailable,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			result := repository.Errors.Translate("read aggregate", tt.source)
			if !errors.Is(result, tt.want) {
				t.Fatalf("unexpected classification: %v", result)
			}
			if result == nil {
				return
			}
			var driver *pgconn.PgError
			if errors.As(result, &driver) || strings.Contains(result.Error(), "private database details") {
				t.Fatal("database implementation escaped repository")
			}
			if _, translated := apperr.As(tt.source); !translated && tt.source != tt.want && errors.Is(result, tt.source) {
				t.Fatal("source error escaped repository")
			}
		})
	}
}
