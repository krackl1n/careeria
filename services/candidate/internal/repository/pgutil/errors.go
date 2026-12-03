package pgutil

import (
	"errors"
	"fmt"

	pgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
)

func Error(operation string, err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%s: %w", operation, domain.ErrNotFound)
	}

	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		switch pg.Code {
		case "23505", "40001", "40P01":
			return fmt.Errorf("%s: %w", operation, domain.ErrConflict)
		case "23503", "23514", "23502":
			return fmt.Errorf("%s: %w", operation, domain.ErrInvalid)
		}
	}

	return fmt.Errorf("%s: %w", operation, err)
}
