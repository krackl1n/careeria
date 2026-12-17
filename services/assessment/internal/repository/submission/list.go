package submission

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) List(ctx context.Context, parentID uuid.UUID, limit int, cursor *readmodel.TimeCursor) (readmodel.SubmissionPage, error) {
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
WHERE s.session_id=$1 AND ($2::timestamptz IS NULL OR (s.created_at,s.id)<($2,$3::uuid))
ORDER BY s.created_at DESC,s.id DESC
LIMIT $4
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, parentID, at, id, limit+1)
	if err != nil {
		return readmodel.SubmissionPage{}, repository.Errors.Translate("submission.List", err)
	}

	defer rows.Close()
	result := readmodel.SubmissionPage{}
	for rows.Next() {
		m, err := scan(rows)
		if err != nil {
			return readmodel.SubmissionPage{}, repository.Errors.Translate("submission.List", err)
		}

		entity, err := toDomain(m)
		if err != nil {
			return readmodel.SubmissionPage{}, repository.Errors.Translate("submission.List", err)
		}

		result.Submissions = append(result.Submissions, entity)
	}
	if err := rows.Err(); err != nil {
		return readmodel.SubmissionPage{}, repository.Errors.Translate("submission.List", err)
	}

	if len(result.Submissions) > limit {
		last := result.Submissions[limit-1]
		result.Next = &readmodel.TimeCursor{CreatedAt: last.CreatedAt, ID: last.ID}
		result.Submissions = result.Submissions[:limit]
	}

	return result, nil
}
