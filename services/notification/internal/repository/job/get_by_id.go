package job

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain/job"
	"github.com/krackl1n/careeria/services/notification/internal/repository"
)

func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Job, error) {
	const query = `
SELECT
 id,
 created_by,
 recipient_id,
 template_revision_id,
 template_payload,
 rendered_subject,
 rendered_body,
 status,
 scheduled_at,
 next_attempt_at,
 attempt_count,
 lease_token,
 lease_until,
 version,
 created_at,
 updated_at
FROM public.delivery_jobs
WHERE id = $1
`
	source := r.client.Executor(ctx).QueryRow(ctx, query, id)
	m, err := scan(source)
	if err != nil {
		return nil, repository.Errors.Translate("job.GetByID", err)
	}
	return toDomain(m)
}
