package submission

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) GetExecutions(ctx context.Context, ids []uuid.UUID) ([]readmodel.Execution, error) {
	if len(ids) > 1000 {
		return nil, fmt.Errorf("submission.GetExecutions: %w", repository.ErrInvalid)
	}
	const query = `
SELECT
    s.id,
    s.revision_id,
    s.session_id,
    s.task_id,
    s.language,
    s.source_code,
    s.status,
    s.runner_operation_id,
    s.execution_time_ms,
    s.peak_memory_bytes,
    s.version,
    s.created_at,
    s.updated_at,
    t.test_suite_file_id
FROM public.task_submissions s
JOIN public.assessment_tasks t ON t.revision_id=s.revision_id AND t.id=s.task_id
WHERE s.id=ANY($1::uuid[])
ORDER BY s.id
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, ids)
	if err != nil {
		return nil, repository.Errors.Translate("submission.GetExecutions", err)
	}
	defer rows.Close()
	result := make([]readmodel.Execution, 0)
	for rows.Next() {
		var m row
		var file pgtype.UUID
		err := rows.Scan(
			&m.ID,
			&m.RevisionID,
			&m.SessionID,
			&m.TaskID,
			&m.Language,
			&m.SourceCode,
			&m.Status,
			&m.RunnerOperationID,
			&m.ExecutionTime,
			&m.PeakMemory,
			&m.Version,
			&m.CreatedAt,
			&m.UpdatedAt,
			&file,
		)
		if err != nil {
			return nil, repository.Errors.Translate("submission.GetExecutions", err)
		}
		entity, err := toDomain(m)
		if err != nil {
			return nil, repository.Errors.Translate("submission.GetExecutions", err)
		}
		result = append(result, readmodel.Execution{Submission: entity, TestSuiteFileID: postgres.UUIDValue(file)})
	}
	return result, repository.Errors.Translate("submission.GetExecutions", rows.Err())
}
