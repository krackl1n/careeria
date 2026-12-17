package runnerjob

import (
	"context"
	"fmt"

	"github.com/krackl1n/careeria/postgres"
	errorsdomain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/runnerjob"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) Update(ctx context.Context, entity *domain.Job, expected int64) error {
	if err := repository.RequireTransaction(ctx, "runnerjob.Update"); err != nil {
		return err
	}

	if entity == nil || expected < 1 || entity.Version <= expected {
		return fmt.Errorf("runnerjob.Update: %w", repository.ErrInvalid)
	}

	const query = `
UPDATE public.runner_jobs
SET status=$1,
    attempts=$2,
    next_attempt_at=$3,
    lease_token=$4,
    lease_until=$5,
    last_error_code=$6,
    version=$7,
    updated_at=$8
WHERE submission_id=$9
  AND runner_operation_id=$10
  AND created_at=$11
  AND version=$12
  AND updated_at<=$8
`
	tag, err := r.client.Executor(ctx).Exec(ctx, query,
		string(entity.Status),
		entity.Attempts,
		postgres.OptionalTime(entity.NextAttemptAt),
		postgres.OptionalUUID(entity.LeaseToken),
		postgres.OptionalTime(entity.LeaseUntil),
		entity.LastErrorCode,
		entity.Version,
		entity.UpdatedAt,
		entity.SubmissionID,
		entity.RunnerOperationID,
		entity.CreatedAt,
		expected,
	)
	if err != nil {
		return repository.Errors.Translate("runnerjob.Update", err)
	}

	if tag.RowsAffected() != 1 {
		return fmt.Errorf("runnerjob.Update: %w", errorsdomain.ErrVersionConflict)
	}

	return nil
}
