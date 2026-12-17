package cleanup

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/postgres"
	errorsdomain "github.com/krackl1n/careeria/services/file/internal/domain"
	domain "github.com/krackl1n/careeria/services/file/internal/domain/cleanup"
	"github.com/krackl1n/careeria/services/file/internal/repository"
)

const saveLeasedQuery = `
UPDATE public.file_cleanup_jobs
SET state = $4,
    next_attempt_at = $5,
    lease_token = $6,
    lease_until = $7,
    last_error_code = NULLIF($8, ''),
    version = $9,
    updated_at = $10
WHERE id = $1 AND version = $2 AND lease_token = $3
    AND state = 'PROCESSING' AND lease_until > $10 AND lease_until > clock_timestamp()
    AND file_id = $11 AND operation_id = $12 AND reason = $13
    AND attempts = $14 AND not_before = $15 AND created_at = $16
`

func (r *PostgresRepository) SaveLeased(ctx context.Context, entity *domain.Job, expected int64, token uuid.UUID) error {
	if entity == nil || expected < 1 || entity.Version <= expected || token == uuid.Nil {
		return fmt.Errorf("cleanup.SaveLeased: %w", repository.ErrInvalid)
	}

	tag, err := r.client.Executor(ctx).Exec(
		ctx,
		saveLeasedQuery,
		entity.ID,
		expected,
		token,
		string(entity.State),
		postgres.OptionalTime(entity.NextAttemptAt),
		postgres.OptionalUUID(entity.LeaseToken),
		postgres.OptionalTime(entity.LeaseUntil),
		entity.LastErrorCode,
		entity.Version,
		entity.UpdatedAt,
		entity.FileID,
		entity.OperationID,
		entity.Reason,
		entity.Attempts,
		entity.NotBefore,
		entity.CreatedAt,
	)
	if err != nil {
		return repository.Errors.Translate("cleanup.SaveLeased", err)
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("cleanup.SaveLeased: %w", errorsdomain.ErrLeaseLost)
	}
	return nil
}
