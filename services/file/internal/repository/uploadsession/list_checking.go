package uploadsession

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/file/internal/repository"
)

func (r *PostgresRepository) ListChecking(ctx context.Context, cutoff time.Time, limit int) ([]uuid.UUID, error) {
	if limit < 1 {
		return nil, fmt.Errorf("list checking uploads: %w", repository.ErrInvalid)
	}
	const query = `
SELECT u.id
FROM public.upload_sessions u
JOIN public.files f ON f.id = u.file_id
JOIN public.file_bindings b ON b.id = u.initial_binding_id AND b.file_id = f.id
WHERE u.state = 'COMPLETED' AND f.state = 'CHECKING' AND b.status = 'PENDING'
    AND (f.updated_at <= $1 OR NOT EXISTS (
        SELECT 1 FROM public.file_checks c WHERE c.file_id = f.id
    ))
ORDER BY f.updated_at, u.id
LIMIT $2
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, cutoff, limit)
	if err != nil {
		return nil, repository.Errors.Translate("list checking uploads", err)
	}
	defer rows.Close()
	ids := make([]uuid.UUID, 0, limit)
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, repository.Errors.Translate("scan checking upload", err)
		}
		ids = append(ids, id)
	}
	return ids, repository.Errors.Translate("read checking uploads", rows.Err())
}
