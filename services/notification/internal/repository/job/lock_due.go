package job

import (
	"context"
	"time"

	pgx "github.com/jackc/pgx/v5"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain/job"
	"github.com/krackl1n/careeria/services/notification/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) LockDue(ctx context.Context, now time.Time, limit int) ([]*domain.Job, error) {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return nil, repository.ErrTransactionRequired
	}
	if limit < 1 || now.IsZero() {
		return nil, repository.ErrInvalid
	}
	const query = `
SELECT
    id,
    created_by,
    recipient_id,
    template_revision_id,
    template_payload,
    rendered_subject,
    rendered_body,
    status,
    scheduled_at,
    next_attempt_at,
    attempt_count,
    lease_token,
    lease_until,
    version,
    created_at,
    updated_at
FROM public.delivery_jobs
WHERE status IN ('PENDING', 'RETRY')
    AND scheduled_at <= $1
    AND (next_attempt_at IS NULL OR next_attempt_at <= $1)
ORDER BY COALESCE(next_attempt_at, scheduled_at), id
LIMIT $2
FOR UPDATE SKIP LOCKED
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, now, limit)
	if err != nil {
		return nil, repository.Errors.Translate("lock due jobs", err)
	}
	defer rows.Close()
	result := make([]*domain.Job, 0)
	for rows.Next() {
		m, err := scan(rows)
		if err != nil {
			return nil, repository.Errors.Translate("scan due jobs", err)
		}
		e, err := toDomain(m)
		if err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	if err := rows.Err(); err != nil {
		return nil, repository.Errors.Translate("read due jobs", err)
	}
	return result, nil
}
