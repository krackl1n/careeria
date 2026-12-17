package submission

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	errorsdomain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) UpdateMany(ctx context.Context, entities []*domain.Submission, versions []int64) error {
	if err := repository.RequireTransaction(ctx, "submission.UpdateMany"); err != nil {
		return err
	}
	if len(entities) != len(versions) || len(entities) > 1000 {
		return fmt.Errorf("submission.UpdateMany: %w", repository.ErrInvalid)
	}
	if len(entities) == 0 {
		return nil
	}
	const query = `
UPDATE public.task_submissions
SET status=$1,
    execution_time_ms=$2,
    peak_memory_bytes=$3,
    version=$4,
    updated_at=$5
WHERE id=$6
  AND revision_id=$7
  AND session_id=$8
  AND task_id=$9
  AND language=$10
  AND source_code=$11
  AND runner_operation_id=$12
  AND created_at=$13
  AND version=$14 AND status IN ('PENDING','RUNNING')
  AND updated_at<=$5
`
	batch := &pgx.Batch{}
	seen := make(map[uuid.UUID]bool)
	for i, entity := range entities {
		expected := versions[i]
		if entity == nil || expected < 1 || entity.Version <= expected || seen[entity.ID] {
			return fmt.Errorf("submission.UpdateMany: %w", repository.ErrInvalid)
		}
		seen[entity.ID] = true
		var execution, memory *int64
		if value, present := entity.Metrics.ExecutionTimeMS(); present {
			execution = &value
		}
		if value, present := entity.Metrics.PeakMemoryBytes(); present {
			memory = &value
		}
		batch.Queue(query,
			string(entity.Status),
			execution,
			memory,
			entity.Version,
			entity.UpdatedAt,
			entity.ID,
			entity.RevisionID,
			entity.SessionID,
			entity.TaskID,
			entity.Language,
			entity.SourceCode,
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
			return repository.Errors.Translate("submission.UpdateMany", err)
		}
		if tag.RowsAffected() != 1 {
			return fmt.Errorf("submission.UpdateMany: %w", errorsdomain.ErrVersionConflict)
		}
	}
	return repository.Errors.Translate("submission.UpdateMany", results.Close())
}
