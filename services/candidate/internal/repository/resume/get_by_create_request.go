package resume

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
)

const getByCreateRequestQuery = `
SELECT t.id,
       t.candidate_id,
       t.title,
       t.language,
       t.lifecycle,
       t.active_version_id,
       t.version,
       t.created_at,
       t.updated_at,
       t.create_request_hash
FROM public.resumes t
WHERE t.create_request_id = $1
`

func (r *PostgresRepository) GetByCreateRequest(ctx context.Context, id uuid.UUID) (*domain.Resume, string, error) {
	var hash string
	var entity *domain.Resume
	source := r.client.Executor(ctx).QueryRow(ctx, getByCreateRequestQuery, id)
	m, err := scanWithHash(source, &hash)
	if err != nil {
		return nil, "", err
	}

	entity, err = toDomain(m)
	return entity, hash, err
}
