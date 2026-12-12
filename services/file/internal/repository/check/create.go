package check

import (
	"context"
	"fmt"

	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/file/internal/domain/check"
	"github.com/krackl1n/careeria/services/file/internal/repository"
)

func (r *PostgresRepository) Create(ctx context.Context, entity *domain.Check) error {
	if entity == nil {
		return fmt.Errorf("check.Create: %w", repository.ErrInvalid)
	}

	const query = `
INSERT INTO public.file_checks (
    id,
    file_id,
    operation_id,
    check_type,
    storage_version_id,
    status,
    safe_result_code,
    created_at,
    started_at,
    completed_at
)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    NULLIF($7, ''),
    $8,
    $9,
    $10
)
`
	_, err := r.client.Executor(ctx).Exec(
		ctx,
		query,
		entity.ID,
		entity.FileID,
		entity.OperationID,
		string(entity.Type),
		entity.ObjectVersionID,
		string(entity.Status),
		entity.ResultCode,
		entity.CreatedAt,
		postgres.OptionalTime(entity.StartedAt),
		postgres.OptionalTime(entity.CompletedAt),
	)
	return repository.Errors.Translate("check.Create", err)
}
