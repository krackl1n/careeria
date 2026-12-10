package company

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	errorsdomain "github.com/krackl1n/careeria/services/company/internal/domain"
	domain "github.com/krackl1n/careeria/services/company/internal/domain/company"
	"github.com/krackl1n/careeria/services/company/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) AdvanceVersions(ctx context.Context, companies []*domain.Company, now time.Time) error {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return fmt.Errorf("save batch: %w", repository.ErrTransactionRequired)
	}

	if len(companies) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, len(companies))
	versions := make([]int64, len(companies))
	for i, c := range companies {
		if c == nil {
			return fmt.Errorf("advance company versions: %w", repository.ErrInvalid)
		}
		ids[i] = c.ID
		versions[i] = c.Version
	}

	const query = `
WITH updated AS (
 UPDATE public.companies c
 SET version = c.version + 1, updated_at = $3
 FROM UNNEST($1::uuid[],$2::bigint[]) AS input(id,version)
 WHERE c.id = input.id AND c.version = input.version
   AND c.version < 9223372036854775807 AND c.updated_at <= $3
 RETURNING c.id
)
SELECT count(*) FROM updated
`
	var count int
	err := r.client.Executor(ctx).QueryRow(ctx, query, ids, versions, now).Scan(&count)
	if err != nil {
		return repository.Errors.Translate("advance company versions", err)
	}

	if count != len(companies) {
		return fmt.Errorf("advance company versions: %w", errorsdomain.ErrVersionConflict)
	}

	return nil
}
