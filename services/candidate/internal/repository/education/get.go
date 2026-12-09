package education

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/education"
)

func (r *PostgresRepository) Get(ctx context.Context, id uuid.UUID) (*domain.Education, error) {
	const getQuery = `
SELECT t.id,
       t.candidate_id,
       t.institution,
       t.program,
       t.degree,
       t.field_of_study,
       t.started_on,
       t.ended_on,
       t.version,
       t.created_at,
       t.updated_at
FROM public.educations t
WHERE t.id = $1
`

	source := r.client.Executor(ctx).QueryRow(ctx, getQuery, id)
	m, err := scan(source)
	if err != nil {
		return nil, apperr.Wrap("education.Get", err)
	}

	return toDomain(m)
}
