package resumepreference

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/resumepreference"
)

func (r *PostgresRepository) Get(ctx context.Context, id uuid.UUID) (*domain.Preference, error) {
	const getQuery = `
SELECT t.candidate_id,
       t.primary_resume_id,
       t.version,
       t.created_at,
       t.updated_at
FROM public.candidate_resume_preferences t
WHERE t.candidate_id = $1
`

	source := r.client.Executor(ctx).QueryRow(ctx, getQuery, id)
	m, err := scan(source)
	if err != nil {
		return nil, apperr.Wrap("resumepreference.Get", err)
	}

	return toDomain(m)
}
