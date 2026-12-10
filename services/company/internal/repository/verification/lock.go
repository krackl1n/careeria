package verification

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	domain "github.com/krackl1n/careeria/services/company/internal/domain/verification"
	"github.com/krackl1n/careeria/services/company/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) Lock(ctx context.Context, companyID, id uuid.UUID) (*domain.Request, error) {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return nil, fmt.Errorf("verification.Lock: %w", repository.ErrTransactionRequired)
	}

	const query = `
SELECT
 id,
 company_id,
 submitted_by,
 ordinal,
 status,
 submitted_legal_name,
 submitted_registration_country,
 submitted_registration_number,
 submitted_at,
 decided_by,
 decided_at,
 decision_reason,
 version
FROM public.verification_requests
WHERE company_id = $1 AND id = $2
FOR UPDATE
`

	source := r.client.Executor(ctx).QueryRow(ctx, query, companyID, id)
	m, err := scan(source)
	if err != nil {
		return nil, repository.Errors.Translate("verification.Lock", err)
	}

	return toDomain(m), nil
}
