package attachmentcleanup

import (
	"context"
	"fmt"
	"time"

	pgx "github.com/jackc/pgx/v5"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain/attachmentcleanup"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) LockExpired(ctx context.Context, now time.Time, limit int) ([]*domain.Job, error) {
	if tx, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok || tx == nil {
		return nil, fmt.Errorf("attachmentcleanup.LockExpired: %w", repository.ErrTransactionRequired)
	}

	if limit < 1 || limit > 1000 || now.IsZero() {
		return nil, fmt.Errorf("attachmentcleanup.LockExpired: %w", repository.ErrInvalid)
	}

	const query = `
SELECT
    id,
    file_id,
    message_id,
    binding_id,
    bind_operation_id,
    release_operation_id,
    reason,
    state,
    attempts,
    not_before,
    next_attempt_at,
    lease_token,
    lease_until,
    last_error_code,
    version,
    created_at,
    updated_at
FROM public.attachment_cleanup_jobs
WHERE state='PROCESSING' AND lease_until <= $1
ORDER BY lease_until,id
LIMIT $2
FOR UPDATE SKIP LOCKED
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, now, limit)
	if err != nil {
		return nil, repository.Errors.Translate("attachmentcleanup.LockExpired", err)
	}

	defer rows.Close()
	result := make([]*domain.Job, 0)
	for rows.Next() {
		m, err := scan(rows)
		if err != nil {
			return nil, repository.Errors.Translate("attachmentcleanup.LockExpired", err)
		}

		result = append(result, toDomain(m))
	}

	return result, repository.Errors.Translate("attachmentcleanup.LockExpired", rows.Err())
}
