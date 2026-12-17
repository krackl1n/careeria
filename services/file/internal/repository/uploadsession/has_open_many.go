package uploadsession

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/file/internal/repository"
)

func (r *PostgresRepository) HasOpenMany(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]bool, error) {
	const query = `
SELECT file_id
FROM public.upload_sessions
WHERE file_id = ANY($1::uuid[])
    AND state IN ('INITIALIZING','UPLOADING','COMPLETING')
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, ids)
	if err != nil {
		return nil, repository.Errors.Translate("find protected uploads", err)
	}
	defer rows.Close()
	result := make(map[uuid.UUID]bool, len(ids))
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, repository.Errors.Translate("scan protected upload", err)
		}
		result[id] = true
	}
	return result, repository.Errors.Translate("read protected uploads", rows.Err())
}
