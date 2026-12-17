package runnerjob

import (
	"context"
	"fmt"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/runnerjob"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) Create(ctx context.Context, entity *domain.Job) error {
	if err := repository.RequireTransaction(ctx, "runnerjob.Create"); err != nil {
		return err
	}

	if entity == nil || entity.Version != 1 {
		return fmt.Errorf("runnerjob.Create: %w", repository.ErrInvalid)
	}

	if entity.Status != domain.Pending || entity.Attempts != 0 {
		return fmt.Errorf("runnerjob.Create: %w", repository.ErrInvalid)
	}

	const query = `
INSERT INTO public.runner_jobs (
    submission_id,
    runner_operation_id,
    status,
    attempts,
    version,
    created_at,
    updated_at
) VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7
)
`
	_, err := r.client.Executor(ctx).Exec(ctx, query,
		entity.SubmissionID,
		entity.RunnerOperationID,
		string(entity.Status),
		entity.Attempts,
		entity.Version,
		entity.CreatedAt,
		entity.UpdatedAt,
	)
	if err != nil {
		return repository.Errors.Translate("runnerjob.Create", err)
	}

	return nil
}
