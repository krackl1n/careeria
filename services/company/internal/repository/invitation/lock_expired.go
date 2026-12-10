package invitation

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	domain "github.com/krackl1n/careeria/services/company/internal/domain/invitation"
	"github.com/krackl1n/careeria/services/company/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) LockExpired(ctx context.Context, companyIDs []uuid.UUID, now time.Time, limit int) ([]*domain.Invitation, error) {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return nil, fmt.Errorf("lock expiry batch: %w", repository.ErrTransactionRequired)
	}

	if now.IsZero() || limit < 1 {
		return nil, fmt.Errorf("lock expired invitations: %w", repository.ErrInvalid)
	}

	const query = `
SELECT
    id,
    company_id,
    invitee_identity_id,
    proposed_role,
    status,
    invited_by,
    expires_at,
    accepted_at,
    version,
    created_at,
    updated_at
FROM public.company_invitations
WHERE company_id = ANY($1::uuid[]) AND status = 'PENDING' AND expires_at <= $2
ORDER BY company_id,id
LIMIT $3
FOR UPDATE
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, companyIDs, now, limit)
	if err != nil {
		return nil, repository.Errors.Translate("lock expired invitations", err)
	}
	defer rows.Close()
	result := make([]*domain.Invitation, 0)
	for rows.Next() {
		m, err := scan(rows)
		if err != nil {
			return nil, repository.Errors.Translate("scan expired invitation", err)
		}
		result = append(result, toDomain(m))
	}

	if err := rows.Err(); err != nil {
		return nil, repository.Errors.Translate("read expired invitations", err)
	}

	return result, nil
}
