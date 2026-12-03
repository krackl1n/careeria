package education

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/education"
)

func (r *PostgresRepository) Get(ctx context.Context, id uuid.UUID) (*domain.Education, error) {
	m, err := scan(r.client.Executor(ctx).QueryRow(ctx, "SELECT "+columns+" FROM public.educations t WHERE t.id=$1", id))
	if err != nil {
		return nil, err
	}
	return toDomain(m)
}
