package application

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
)

func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.JobApplication, error) {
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
`
	source := r.client.Executor(ctx).QueryRow(ctx, query, id)
	model, err := scan(source)
	if err != nil {
		return nil, databaseErrors.Translate("application.GetByID", err)
	}
	return toDomain(model), nil
}

func (r *PostgresRepository) ListScoped(ctx context.Context, candidate, vacancy, after uuid.UUID, limit int) ([]*domain.JobApplication, error) {
	const query = `SELECT id,vacancy_id,candidate_id,current_stage,version,created_at,updated_at FROM public.applications WHERE id>$1 AND (candidate_id=$2 OR vacancy_id=$3) ORDER BY id LIMIT $4`
	rows, err := r.client.Executor(ctx).Query(ctx, query, after, candidate, vacancy, limit)
	if err != nil {
		return nil, databaseErrors.Translate("application.ListScoped", err)
	}
	defer rows.Close()
	var items []*domain.JobApplication
	for rows.Next() {
		v, err := scan(rows)
		if err != nil {
			return nil, databaseErrors.Translate("application.ListScoped", err)
		}
		items = append(items, toDomain(v))
	}
	return items, rows.Err()
}
