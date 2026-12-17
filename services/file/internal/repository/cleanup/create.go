package cleanup

import (
	"context"
	"fmt"

	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/file/internal/domain/cleanup"
	"github.com/krackl1n/careeria/services/file/internal/repository"
)

const createQuery = `
INSERT INTO public.file_cleanup_jobs (
    id,
    file_id,
    operation_id,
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
)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7,
    $8,
    $9,
    $10,
    NULLIF($11, ''),
    $12,
    $13,
    $14
)
`

func (r *PostgresRepository) Create(ctx context.Context, entity *domain.Job) error {
	if entity == nil || entity.Version != 1 {
		return fmt.Errorf("cleanup.Create: %w", repository.ErrInvalid)
	}

	_, err := r.client.Executor(ctx).Exec(
		ctx,
		createQuery,
		entity.ID,
		entity.FileID,
		entity.OperationID,
		entity.Reason,
		string(entity.State),
		entity.Attempts,
		entity.NotBefore,
		postgres.OptionalTime(entity.NextAttemptAt),
		postgres.OptionalUUID(entity.LeaseToken),
		postgres.OptionalTime(entity.LeaseUntil),
		entity.LastErrorCode,
		entity.Version,
		entity.CreatedAt,
		entity.UpdatedAt,
	)
	return repository.Errors.Translate("cleanup.Create", err)
}
