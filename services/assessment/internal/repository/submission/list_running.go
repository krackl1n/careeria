package submission

import (
	"context"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) ListRunning(ctx context.Context, limit int, cursor *readmodel.TimeCursor) (readmodel.SubmissionPage, error) {
	if err := repository.ValidatePage(limit, cursor); err != nil {
		return readmodel.SubmissionPage{}, err
	}

	var at, id any
	if cursor != nil {
		at, id = cursor.CreatedAt, cursor.ID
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
    s.updated_at
FROM public.task_submissions s
WHERE s.status IN ('PENDING','RUNNING')
  AND EXISTS(SELECT 1 FROM public.runner_jobs j WHERE j.submission_id=s.id AND j.status='DISPATCHED')
  AND ($1::timestamptz IS NULL OR (s.created_at,s.id)<($1,$2::uuid))
ORDER BY s.created_at DESC,s.id DESC
LIMIT $3
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, at, id, limit+1)
	if err != nil {
		return readmodel.SubmissionPage{}, repository.Errors.Translate("submission.ListRunning", err)
	}

	defer rows.Close()
	result := readmodel.SubmissionPage{}
	for rows.Next() {
		m, err := scan(rows)
		if err != nil {
			return readmodel.SubmissionPage{}, repository.Errors.Translate("submission.ListRunning", err)
		}

		entity, err := toDomain(m)
		if err != nil {
			return readmodel.SubmissionPage{}, repository.Errors.Translate("submission.ListRunning", err)
		}

		result.Submissions = append(result.Submissions, entity)
	}
	if err := rows.Err(); err != nil {
		return readmodel.SubmissionPage{}, repository.Errors.Translate("submission.ListRunning", err)
	}

	if len(result.Submissions) > limit {
		last := result.Submissions[limit-1]
		result.Next = &readmodel.TimeCursor{CreatedAt: last.CreatedAt, ID: last.ID}
		result.Submissions = result.Submissions[:limit]
	}

	return result, nil
}
