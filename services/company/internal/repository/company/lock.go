package company

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	domain "github.com/krackl1n/careeria/services/company/internal/domain/company"
	"github.com/krackl1n/careeria/services/company/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) Lock(ctx context.Context, id uuid.UUID) (*domain.Company, error) {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return nil, fmt.Errorf("company.Lock: %w", repository.ErrTransactionRequired)
	}

	const query = `
SELECT
 id,
 name,
 legal_name,
 registration_country,
 registration_number,
 description,
 website_url,
 lifecycle,
 blocked_at,
 blocked_by,
 block_reason,
 version,
 created_at,
 updated_at
FROM public.companies
WHERE id = $1
FOR UPDATE
`

	source := r.client.Executor(ctx).QueryRow(ctx, query, id)
	m, err := scan(source)
	if err != nil {
		return nil, repository.Errors.Translate("company.Lock", err)
	}

	return toDomain(m), nil
}
