package experience

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
)

const getByCreateRequestQuery = `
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
       t.updated_at,
       t.create_request_hash
FROM public.work_experiences t
WHERE t.create_request_id = $1
`

func (r *PostgresRepository) GetByCreateRequest(ctx context.Context, id uuid.UUID) (*domain.Experience, string, error) {
	var hash string
	var entity *domain.Experience
	source := r.client.Executor(ctx).QueryRow(ctx, getByCreateRequestQuery, id)
	m, err := scanWithHash(source, &hash)
	if err != nil {
		return nil, "", err
	}

	entity, err = toDomain(m)
	return entity, hash, err
}
