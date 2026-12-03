package profile

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
)

func (r *PostgresRepository) Get(ctx context.Context, id uuid.UUID) (*domain.Profile, error) {
	m, err := scan(r.client.Executor(ctx).QueryRow(ctx, "SELECT "+columns+" FROM public.candidate_profiles t WHERE t.id=$1", id))
	if err != nil {
		return nil, err
	}
	return toDomain(m)
}
