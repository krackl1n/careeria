package member

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	domain "github.com/krackl1n/careeria/services/company/internal/domain/member"
	"github.com/krackl1n/careeria/services/company/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) Lock(ctx context.Context, companyID, id uuid.UUID) (*domain.Member, error) {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return nil, fmt.Errorf("member.Lock: %w", repository.ErrTransactionRequired)
	}

	const query = `
SELECT
 id,
 company_id,
 identity_id,
 role,
 status,
 version,
 created_at,
 updated_at
FROM public.company_members
WHERE company_id = $1 AND id = $2
FOR UPDATE
`

	source := r.client.Executor(ctx).QueryRow(ctx, query, companyID, id)
	m, err := scan(source)
	if err != nil {
		return nil, repository.Errors.Translate("member.Lock", err)
	}

	return toDomain(m), nil
}
