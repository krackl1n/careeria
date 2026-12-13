package attachmentcleanup

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain/attachmentcleanup"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
)

func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Job, error) {
	const query = `
SELECT
    id,
    file_id,
    message_id,
    binding_id,
    bind_operation_id,
    release_operation_id,
    reason,
    state,
    attempts,
    not_before,
    next_attempt_at,
    lease_token,
    lease_until,
    last_error_code,
    version,
    created_at,
    updated_at
FROM public.attachment_cleanup_jobs
WHERE id = $1
`
	m, err := scan(r.client.Executor(ctx).QueryRow(ctx, query, id))
	if err != nil {
		return nil, repository.Errors.Translate("attachmentcleanup.GetByID", err)
	}

	return toDomain(m), nil
}
