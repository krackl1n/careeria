package skillset

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"
)

func (r *PostgresRepository) Get(ctx context.Context, id uuid.UUID) (*domain.SkillSet, error) {
	m, err := scan(r.client.Executor(ctx).QueryRow(ctx, "SELECT "+columns+" FROM public.candidate_skill_sets t WHERE t.candidate_id=$1", id))
	if err != nil {
		return nil, err
	}
	return toDomain(m)
}
