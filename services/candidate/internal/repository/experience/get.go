package experience

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
)

func (r *PostgresRepository) Get(ctx context.Context, id uuid.UUID) (*domain.Experience, error) {
	m, err := scan(r.client.Executor(ctx).QueryRow(ctx, "SELECT "+columns+" FROM public.work_experiences t WHERE t.id=$1", id))
	if err != nil {
		return nil, err
	}
	return toDomain(m)
}
