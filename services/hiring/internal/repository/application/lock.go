package application

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
)

func (r *PostgresRepository) Lock(ctx context.Context, id uuid.UUID) (*domain.JobApplication, error) {
	const query = `
SELECT id,
 vacancy_id,
 candidate_id,
 current_stage,
 version,
 created_at,
 updated_at
FROM public.applications
WHERE id = $1
FOR UPDATE
`
	source := r.client.Executor(ctx).QueryRow(ctx, query, id)
	model, err := scan(source)
	if err != nil {
		return nil, databaseErrors.Translate("application.Lock", err)
	}
	return toDomain(model), nil
}
