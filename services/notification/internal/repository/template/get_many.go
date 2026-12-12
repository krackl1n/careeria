package template

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain/template"
	"github.com/krackl1n/careeria/services/notification/internal/repository"
)

func (r *PostgresRepository) GetMany(ctx context.Context, ids []uuid.UUID) ([]*domain.Template, error) {
	const query = `
SELECT
 id,
 template_key,
 status,
 version,
 created_at,
 updated_at
FROM public.notification_templates
WHERE id = ANY($1::uuid[])
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, ids)
	if err != nil {
		return nil, repository.Errors.Translate("list notification templates", err)
	}
	defer rows.Close()
	result := make([]*domain.Template, 0, len(ids))
	for rows.Next() {
		m, err := scan(rows)
		if err != nil {
			return nil, repository.Errors.Translate("scan notification template", err)
		}
		result = append(result, toDomain(m))
	}
	return result, repository.Errors.Translate("read notification templates", rows.Err())
}
