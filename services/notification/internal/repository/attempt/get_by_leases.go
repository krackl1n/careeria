package attempt

import (
	"context"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain/attempt"
	"github.com/krackl1n/careeria/services/notification/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) GetByLeases(ctx context.Context, jobIDs, tokens []uuid.UUID) ([]*domain.Attempt, error) {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return nil, repository.ErrTransactionRequired
	}
	if len(jobIDs) != len(tokens) {
		return nil, repository.ErrInvalid
	}
	const query = `
SELECT
    a.id,
    a.job_id,
    a.ordinal,
    a.lease_token,
    a.status,
    a.provider_message_id,
    a.error_class,
    a.started_at,
    a.finished_at
FROM public.delivery_attempts a
JOIN UNNEST($1::uuid[], $2::uuid[]) AS input(job_id, token)
    ON a.job_id = input.job_id AND a.lease_token = input.token
WHERE a.status = 'STARTED'
ORDER BY a.job_id
FOR UPDATE OF a
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, jobIDs, tokens)
	if err != nil {
		return nil, repository.Errors.Translate("read lease attempts", err)
	}
	defer rows.Close()
	result := make([]*domain.Attempt, 0)
	for rows.Next() {
		m, err := scan(rows)
		if err != nil {
			return nil, repository.Errors.Translate("scan lease attempt", err)
		}
		result = append(result, toDomain(m))
	}
	if err := rows.Err(); err != nil {
		return nil, repository.Errors.Translate("read lease attempts", err)
	}
	return result, nil
}
