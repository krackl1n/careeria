package resumepreference

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/resumepreference"
)

func (r *PostgresRepository) Get(ctx context.Context, id uuid.UUID) (*domain.Preference, error) {
	m, err := scan(r.client.Executor(ctx).QueryRow(ctx, "SELECT "+columns+" FROM public.candidate_resume_preferences t WHERE t.candidate_id=$1", id))
	if err != nil {
		return nil, err
	}
	return toDomain(m)
}
