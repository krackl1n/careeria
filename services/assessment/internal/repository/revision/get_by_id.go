package revision

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	errorsdomain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Revision, error) {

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
WHERE id=$1
`
	m, err := scan(r.client.Executor(ctx).QueryRow(ctx, query, id))
	if err != nil {
		return nil, repository.Errors.Translate("revision.GetByID", err)
	}

	criteria, tasks, err := r.readChildren(ctx, id)
	if err != nil {
		return nil, err
	}

	const versionQuery = `SELECT version FROM public.template_revisions WHERE id=$1`

	var currentVersion int64
	if err := r.client.Executor(ctx).QueryRow(ctx, versionQuery, id).Scan(&currentVersion); err != nil {
		return nil, repository.Errors.Translate("revision.GetByID verify", err)
	}

	if currentVersion != m.Version {
		return nil, fmt.Errorf("revision.GetByID: %w", errorsdomain.ErrVersionConflict)
	}

	return toDomain(m, criteria, tasks)
}
