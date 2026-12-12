package template

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain/template"
	"github.com/krackl1n/careeria/services/notification/internal/repository"
)

func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Template, error) {
	const query = `
SELECT
 id,
 template_key,
 status,
 version,
 created_at,
 updated_at
FROM public.notification_templates
WHERE id = $1
`
	source := r.client.Executor(ctx).QueryRow(ctx, query, id)
	m, err := scan(source)
	if err != nil {
		return nil, repository.Errors.Translate("template.GetByID", err)
	}
	return toDomain(m), nil
}
