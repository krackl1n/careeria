package template

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/template"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) Lock(ctx context.Context, id uuid.UUID) (*domain.Template, error) {
	if err := repository.RequireTransaction(ctx, "template.Lock"); err != nil {
		return nil, err
	}

	const query = `
SELECT
    s.id,
    s.company_id,
    s.title,
    s.last_revision_ordinal,
    s.version,
    s.created_at,
    s.updated_at
FROM public.assessment_templates s
WHERE s.id=$1
FOR UPDATE OF s
`
	m, err := scan(r.client.Executor(ctx).QueryRow(ctx, query, id))
	if err != nil {
		return nil, repository.Errors.Translate("template.Lock", err)
	}

	entity, err := toDomain(m)
	if err != nil {
		return nil, repository.Errors.Translate("template.Lock", err)
	}

	return entity, nil
}
