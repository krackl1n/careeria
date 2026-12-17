package template

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) List(ctx context.Context, parentID uuid.UUID, limit int, cursor *readmodel.TimeCursor) (readmodel.TemplatePage, error) {
	if err := repository.ValidatePage(limit, cursor); err != nil {
		return readmodel.TemplatePage{}, err
	}

	var at, id any
	if cursor != nil {
		at, id = cursor.CreatedAt, cursor.ID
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
WHERE s.company_id=$1 AND ($2::timestamptz IS NULL OR (s.created_at,s.id)<($2,$3::uuid))
ORDER BY s.created_at DESC,s.id DESC
LIMIT $4
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, parentID, at, id, limit+1)
	if err != nil {
		return readmodel.TemplatePage{}, repository.Errors.Translate("template.List", err)
	}

	defer rows.Close()
	result := readmodel.TemplatePage{}
	for rows.Next() {
		m, err := scan(rows)
		if err != nil {
			return readmodel.TemplatePage{}, repository.Errors.Translate("template.List", err)
		}

		entity, err := toDomain(m)
		if err != nil {
			return readmodel.TemplatePage{}, repository.Errors.Translate("template.List", err)
		}

		result.Templates = append(result.Templates, entity)
	}
	if err := rows.Err(); err != nil {
		return readmodel.TemplatePage{}, repository.Errors.Translate("template.List", err)
	}

	if len(result.Templates) > limit {
		last := result.Templates[limit-1]
		result.Next = &readmodel.TimeCursor{CreatedAt: last.CreatedAt, ID: last.ID}
		result.Templates = result.Templates[:limit]
	}

	return result, nil
}
