package job

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain/job"
	"github.com/krackl1n/careeria/services/notification/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) Lock(ctx context.Context, id uuid.UUID) (*domain.Job, error) {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return nil, fmt.Errorf("lock notification job: %w", repository.ErrTransactionRequired)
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
WHERE id=$1
FOR UPDATE
`
	source := r.client.Executor(ctx).QueryRow(ctx, query, id)
	m, err := scan(source)
	if err != nil {
		return nil, repository.Errors.Translate("job.Lock", err)
	}
	return toDomain(m)
}
