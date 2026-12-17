package revision

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) Lock(ctx context.Context, templateID, id uuid.UUID) (*domain.Revision, error) {
	if err := repository.RequireTransaction(ctx, "revision.Lock"); err != nil {
		return nil, err
	}

	const query = `
SELECT
    id,
    template_id,
    ordinal,
    assessment_type,
    scoring_kind,
    algorithm_version,
    automatic_weight,
    manual_weight,
    time_limit_minutes,
    passing_threshold,
    status,
    version,
    created_at,
    updated_at,
    published_at
FROM public.template_revisions
WHERE template_id=$1 AND id=$2
FOR UPDATE
`
	m, err := scan(r.client.Executor(ctx).QueryRow(ctx, query, templateID, id))
	if err != nil {
		return nil, repository.Errors.Translate("revision.Lock", err)
	}

	criteria, tasks, err := r.readChildren(ctx, id)
	if err != nil {
		return nil, err
	}

	return toDomain(m, criteria, tasks)
}
