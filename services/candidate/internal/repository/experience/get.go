package experience

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
)

func (r *PostgresRepository) Get(ctx context.Context, id uuid.UUID) (*domain.Experience, error) {
	const getQuery = `
SELECT t.id,
       t.candidate_id,
       t.company_name,
       t.company_id,
       t.title,
       t.description,
       t.started_on,
       t.ended_on,
       t.version,
       t.created_at,
       t.updated_at
FROM public.work_experiences t
WHERE t.id = $1
`

	source := r.client.Executor(ctx).QueryRow(ctx, getQuery, id)
	m, err := scan(source)
	if err != nil {
		return nil, apperr.Wrap("experience.Get", err)
	}

	return toDomain(m)
}
