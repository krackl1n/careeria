package preferences

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
)

func (r *PostgresRepository) Get(ctx context.Context, id uuid.UUID) (*domain.Preferences, error) {
	const getQuery = `
SELECT t.candidate_id,
       t.desired_roles,
       t.seniority_levels,
       t.employment_types,
       t.work_formats,
       t.preferred_locations,
       t.willing_to_relocate,
       (t.compensation_min * 100)::bigint,
       (t.compensation_max * 100)::bigint,
       t.compensation_currency,
       t.compensation_period,
       t.version,
       t.created_at,
       t.updated_at
FROM public.career_preferences t
WHERE t.candidate_id = $1
`

	source := r.client.Executor(ctx).QueryRow(ctx, getQuery, id)
	m, err := scan(source)
	if err != nil {
		return nil, apperr.Wrap("preferences.Get", err)
	}

	return toDomain(m)
}
