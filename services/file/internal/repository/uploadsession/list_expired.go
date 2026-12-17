package uploadsession

import (
	"context"
	"fmt"
	"time"

	domain "github.com/krackl1n/careeria/services/file/internal/domain/uploadsession"
	"github.com/krackl1n/careeria/services/file/internal/repository"
)

func (r *PostgresRepository) ListExpired(ctx context.Context, cutoff time.Time, limit int) ([]*domain.Session, error) {
	if limit < 1 {
		return nil, fmt.Errorf("ListExpired: %w", repository.ErrInvalid)
	}
	const query = `
SELECT
    id,
    file_id,
    initial_binding_id,
    caller_service,
    begin_operation_id,
    request_hash,
    state,
    multipart_upload_id,
    expires_at,
    last_upload_url_expires_at,
    version,
    created_at,
    updated_at
FROM public.upload_sessions
WHERE state IN ('INITIALIZING','UPLOADING','COMPLETING') AND expires_at <= $1
ORDER BY expires_at, id
LIMIT $2
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, cutoff, limit)
	if err != nil {
		return nil, repository.Errors.Translate("ListExpired", err)
	}
	defer rows.Close()
	result := make([]*domain.Session, 0, limit)
	for rows.Next() {
		m, err := scan(rows)
		if err != nil {
			return nil, repository.Errors.Translate("scan ListExpired", err)
		}
		result = append(result, toDomain(m))
	}
	return result, repository.Errors.Translate("read ListExpired", rows.Err())
}
