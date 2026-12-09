package skillset

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"
)

func (r *PostgresRepository) Get(ctx context.Context, id uuid.UUID) (*domain.SkillSet, error) {
	const getQuery = `
SELECT t.candidate_id,
       t.version,
       t.created_at,
       t.updated_at,
       ARRAY
    (SELECT skill_key
     FROM public.candidate_skills
     WHERE candidate_id = t.candidate_id
     ORDER BY skill_key),
       ARRAY
    (SELECT display_name
     FROM public.candidate_skills
     WHERE candidate_id = t.candidate_id
     ORDER BY skill_key),
       ARRAY
    (SELECT self_assessed_level
     FROM public.candidate_skills
     WHERE candidate_id = t.candidate_id
     ORDER BY skill_key)
FROM public.candidate_skill_sets t
WHERE t.candidate_id = $1
`

	source := r.client.Executor(ctx).QueryRow(ctx, getQuery, id)
	m, err := scan(source)
	if err != nil {
		return nil, apperr.Wrap("skillset.Get", err)
	}

	return toDomain(m)
}
