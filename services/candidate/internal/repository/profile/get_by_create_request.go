package profile

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
)

func (r *PostgresRepository) GetByCreateRequest(ctx context.Context, id uuid.UUID) (*domain.Profile, string, error) {
	var hash string
	var entity *domain.Profile
	source := r.client.Executor(ctx).QueryRow(ctx, "SELECT "+columns+",t.create_request_hash FROM public.candidate_profiles t WHERE t.create_request_id=$1", id)
	m, err := scanWithHash(source, &hash)
	if err != nil {
		return nil, "", err
	}
	entity, err = toDomain(m)
	return entity, hash, err
}
