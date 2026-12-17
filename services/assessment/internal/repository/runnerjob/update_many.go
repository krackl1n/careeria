package runnerjob

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	"github.com/krackl1n/careeria/postgres"
	errorsdomain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/runnerjob"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) UpdateMany(ctx context.Context, entities []*domain.Job, versions []int64) error {
	if err := repository.RequireTransaction(ctx, "runnerjob.UpdateMany"); err != nil {
		return err
	}

	if len(entities) != len(versions) || len(entities) > 1000 {
		return fmt.Errorf("runnerjob.UpdateMany: %w", repository.ErrInvalid)
	}

	if len(entities) == 0 {
		return nil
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
	batch := &pgx.Batch{}
	seen := make(map[uuid.UUID]bool, len(entities))
	for i, entity := range entities {
		expected := versions[i]
		if entity == nil || expected < 1 || entity.Version <= expected {
			return fmt.Errorf("runnerjob.UpdateMany: %w", repository.ErrInvalid)
		}

		if seen[entity.SubmissionID] {
			return fmt.Errorf("runnerjob.UpdateMany duplicate: %w", repository.ErrInvalid)
		}

		seen[entity.SubmissionID] = true

		batch.Queue(query,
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
	}

	results := r.client.Executor(ctx).SendBatch(ctx, batch)
	defer results.Close()
	for range entities {
		tag, err := results.Exec()
		if err != nil {
			return repository.Errors.Translate("runnerjob.UpdateMany", err)
		}

		if tag.RowsAffected() != 1 {
			return fmt.Errorf("runnerjob.UpdateMany: %w", errorsdomain.ErrVersionConflict)
		}
	}

	return repository.Errors.Translate("runnerjob.UpdateMany", results.Close())
}
