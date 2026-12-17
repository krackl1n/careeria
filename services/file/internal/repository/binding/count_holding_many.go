package binding

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/file/internal/repository"
)

func (r *PostgresRepository) CountHoldingMany(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]int, error) {
	const query = `
WITH requested AS (SELECT DISTINCT unnest($1::uuid[]) AS id)
SELECT requested.id, count(binding.id)
FROM requested
LEFT JOIN public.file_bindings binding
    ON binding.file_id = requested.id AND binding.status IN ('PENDING','ACTIVE')
GROUP BY requested.id
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, ids)
	if err != nil {
		return nil, repository.Errors.Translate("binding.CountHoldingMany", err)
	}
	defer rows.Close()
	result := make(map[uuid.UUID]int, len(ids))
	for rows.Next() {
		var id uuid.UUID
		var count int
		if err := rows.Scan(&id, &count); err != nil {
			return nil, repository.Errors.Translate("scan binding counts", err)
		}
		result[id] = count
	}
	return result, repository.Errors.Translate("read binding counts", rows.Err())
}
