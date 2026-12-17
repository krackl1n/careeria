package submission

import (
	"context"
	"fmt"

	errorsdomain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) Update(ctx context.Context, entity *domain.Submission, expected int64) error {
	if err := repository.RequireTransaction(ctx, "submission.Update"); err != nil {
		return err
	}

	if entity == nil || expected < 1 || entity.Version <= expected {
		return fmt.Errorf("submission.Update: %w", repository.ErrInvalid)
	}

	var execution, memory *int64
	if value, present := entity.Metrics.ExecutionTimeMS(); present {
		execution = &value
	}

	if value, present := entity.Metrics.PeakMemoryBytes(); present {
		memory = &value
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
	tag, err := r.client.Executor(ctx).Exec(ctx, query,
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
	if err != nil {
		return repository.Errors.Translate("submission.Update", err)
	}

	if tag.RowsAffected() != 1 {
		return fmt.Errorf("submission.Update: %w", errorsdomain.ErrVersionConflict)
	}

	return nil
}
