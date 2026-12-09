package resume

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
)

func (r *PostgresRepository) Get(ctx context.Context, id uuid.UUID) (*domain.Resume, error) {
	const getQuery = `
SELECT t.id,
       t.candidate_id,
       t.title,
       t.language,
       t.lifecycle,
       t.active_version_id,
       t.version,
       t.created_at,
       t.updated_at
FROM public.resumes t
WHERE t.id = $1
`

	source := r.client.Executor(ctx).QueryRow(ctx, getQuery, id)
	m, err := scan(source)
	if err != nil {
		return nil, apperr.Wrap("resume.Get", err)
	}

	return toDomain(m)
}
