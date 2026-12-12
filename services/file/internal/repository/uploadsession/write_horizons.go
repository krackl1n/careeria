package uploadsession

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/file/internal/repository"
)

func (r *PostgresRepository) WriteHorizons(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]time.Time, error) {
	const query = `
SELECT file_id, max(GREATEST(expires_at, last_upload_url_expires_at))
FROM public.upload_sessions
WHERE file_id = ANY($1::uuid[])
GROUP BY file_id
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, ids)
	if err != nil {
		return nil, repository.Errors.Translate("uploadsession.WriteHorizons", err)
	}
	defer rows.Close()
	result := make(map[uuid.UUID]time.Time, len(ids))
	for rows.Next() {
		var id uuid.UUID
		var deadline time.Time
		if err := rows.Scan(&id, &deadline); err != nil {
			return nil, repository.Errors.Translate("scan write horizons", err)
		}
		result[id] = deadline.UTC()
	}
	return result, repository.Errors.Translate("read write horizons", rows.Err())
}
