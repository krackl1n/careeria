package resumecleanup

import (
	"context"

	"github.com/google/uuid"
	cleanup "github.com/krackl1n/careeria/services/candidate/internal/domain/resumecleanup"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
)

func (r *PostgresRepository) GetByVersions(ctx context.Context, ids []uuid.UUID) ([]*cleanup.Job, error) {
	if len(ids) == 0 {
		return []*cleanup.Job{}, nil
	}
	const query = `
SELECT id, version, resume_version_id, operation_id, upload_operation_id,
       file_id, reason, status, attempts, next_attempt_at, lease_token,
       lease_until, last_error, created_at, updated_at
FROM public.resume_cleanup_jobs
WHERE resume_version_id = ANY($1::uuid[])
ORDER BY id
FOR UPDATE
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, ids)
	if err != nil {
		return nil, repository.Errors.Translate("read cleanup by versions", err)
	}
	defer rows.Close()
	jobs := make([]*cleanup.Job, 0, len(ids))
	for rows.Next() {
		j, err := scan(rows)
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, j)
	}
	return jobs, repository.Errors.Translate("read cleanup by versions", rows.Err())
}
