package check

import (
	"context"
	"fmt"

	"github.com/krackl1n/careeria/postgres"
	errorsdomain "github.com/krackl1n/careeria/services/file/internal/domain"
	domain "github.com/krackl1n/careeria/services/file/internal/domain/check"
	"github.com/krackl1n/careeria/services/file/internal/repository"
)

func (r *PostgresRepository) Update(ctx context.Context, entity *domain.Check, expected domain.Status) error {
	if entity == nil || entity.Status == expected {
		return fmt.Errorf("check.Update: %w", repository.ErrInvalid)
	}
	const query = `
UPDATE public.file_checks
SET status = $3,
    safe_result_code = NULLIF($4, ''),
    started_at = $5,
    completed_at = $6
WHERE id = $1 AND status = $2
    AND status IN ('PENDING','RUNNING')
    AND file_id = $7 AND operation_id = $8
    AND storage_version_id = $9 AND check_type = $10 AND created_at = $11
    AND (started_at IS NULL OR started_at = $5)
`
	tag, err := r.client.Executor(ctx).Exec(
		ctx,
		query,
		entity.ID,
		string(expected),
		string(entity.Status),
		entity.ResultCode,
		postgres.OptionalTime(entity.StartedAt),
		postgres.OptionalTime(entity.CompletedAt),
		entity.FileID,
		entity.OperationID,
		entity.ObjectVersionID,
		string(entity.Type),
		entity.CreatedAt,
	)
	if err != nil {
		return repository.Errors.Translate("check.Update", err)
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("check.Update: %w", errorsdomain.ErrConflict)
	}
	return nil
}
