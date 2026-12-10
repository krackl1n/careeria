package company

import (
	"context"
	"fmt"
	"time"

	pgx "github.com/jackc/pgx/v5"

	domain "github.com/krackl1n/careeria/services/company/internal/domain/company"
	"github.com/krackl1n/careeria/services/company/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) LockWithExpiredInvitations(ctx context.Context, now time.Time, limit int) ([]*domain.Company, error) {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return nil, fmt.Errorf("lock expiry batch: %w", repository.ErrTransactionRequired)
	}

	if now.IsZero() || limit < 1 {
		return nil, fmt.Errorf("lock expiry companies: %w", repository.ErrInvalid)
	}

	const query = `
SELECT
    c.id,
    c.name,
    c.legal_name,
    c.registration_country,
    c.registration_number,
    c.description,
    c.website_url,
    c.lifecycle,
    c.blocked_at,
    c.blocked_by,
    c.block_reason,
    c.version,
    c.created_at,
    c.updated_at
FROM public.companies c
WHERE EXISTS (
 SELECT 1 FROM public.company_invitations i
 WHERE i.company_id = c.id AND i.status = 'PENDING' AND i.expires_at <= $1
)
ORDER BY c.id
LIMIT $2
FOR UPDATE OF c SKIP LOCKED
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, now, limit)
	if err != nil {
		return nil, repository.Errors.Translate("lock expiry companies", err)
	}
	defer rows.Close()
	result := make([]*domain.Company, 0)
	for rows.Next() {
		m, err := scan(rows)
		if err != nil {
			return nil, repository.Errors.Translate("scan expiry company", err)
		}
		result = append(result, toDomain(m))
	}

	if err := rows.Err(); err != nil {
		return nil, repository.Errors.Translate("read expiry companies", err)
	}

	return result, nil
}
