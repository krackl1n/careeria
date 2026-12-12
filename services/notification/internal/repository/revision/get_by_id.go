package revision

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain/revision"
	"github.com/krackl1n/careeria/services/notification/internal/repository"
)

func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Revision, error) {
	const query = `
SELECT
 id,
 template_id,
 revision,
 channel,
 locale,
 subject_template,
 body_template,
 status,
 version,
 created_at
FROM public.template_revisions
WHERE id = $1
`
	source := r.client.Executor(ctx).QueryRow(ctx, query, id)
	m, err := scan(source)
	if err != nil {
		return nil, repository.Errors.Translate("revision.GetByID", err)
	}
	return toDomain(m), nil
}
