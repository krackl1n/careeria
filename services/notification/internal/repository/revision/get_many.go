package revision

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain/revision"
	"github.com/krackl1n/careeria/services/notification/internal/repository"
)

func (r *PostgresRepository) GetMany(ctx context.Context, ids []uuid.UUID) ([]*domain.Revision, error) {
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
WHERE id = ANY($1::uuid[])
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, ids)
	if err != nil {
		return nil, repository.Errors.Translate("list notification revisions", err)
	}
	defer rows.Close()
	result := make([]*domain.Revision, 0, len(ids))
	for rows.Next() {
		m, err := scan(rows)
		if err != nil {
			return nil, repository.Errors.Translate("scan notification revision", err)
		}
		result = append(result, toDomain(m))
	}
	return result, repository.Errors.Translate("read notification revisions", rows.Err())
}
