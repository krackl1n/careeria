package company

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	"github.com/krackl1n/careeria/services/company/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) AdvanceVersion(ctx context.Context, id uuid.UUID, expected int64, now time.Time) (int64, error) {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return 0, fmt.Errorf("company.AdvanceVersion: %w", repository.ErrTransactionRequired)
	}

	if id == uuid.Nil || expected < 1 || now.IsZero() {
		return 0, fmt.Errorf("company.AdvanceVersion: %w", repository.ErrInvalid)
	}

	const query = `
UPDATE public.companies
SET version = version + 1,
    updated_at = $3
WHERE id = $1
  AND version = $2
  AND version < 9223372036854775807
  AND updated_at <= $3
RETURNING version
`

	var version int64
	err := r.client.Executor(ctx).QueryRow(ctx, query, id, expected, now).Scan(&version)
	if err == pgx.ErrNoRows {
		return 0, fmt.Errorf("company.AdvanceVersion: %w", domain.ErrVersionConflict)
	}

	return version, repository.Errors.Translate("company.AdvanceVersion", err)
}
