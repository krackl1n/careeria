package skillset

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	errorsdomain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
)

func (r *PostgresRepository) Create(ctx context.Context, entity *domain.SkillSet) error {
	const createQuery = `
WITH inserted AS
    (INSERT INTO public.candidate_skill_sets(candidate_id, VERSION, created_at, updated_at)
     VALUES($1,
            $2,
            $3,
            $4) RETURNING candidate_id)
INSERT INTO public.candidate_skills(candidate_id, skill_key, display_name, self_assessed_level)
SELECT candidate_id,
       item.skill_key,
       item.display_name,
       item.level
FROM inserted
CROSS JOIN UNNEST($5::text[],$6::text[],$7::text[]) AS item(skill_key, display_name, LEVEL)
`

	if entity == nil {
		return apperr.Wrap("skillset.Create", errorsdomain.ErrInvalid)
	}

	s := (*entity)
	if s.Version != 1 {
		return apperr.Wrap("skillset.Create", errorsdomain.ErrInvalid)
	}

	keys := make([]string, len(s.Skills))
	names := make([]string, len(s.Skills))
	levels := make([]string, len(s.Skills))
	for i, skill := range s.Skills {
		keys[i] = skill.Key
		names[i] = skill.DisplayName
		levels[i] = string(skill.SelfAssessedLevel)
	}

	_, err := r.client.Executor(ctx).Exec(ctx, createQuery, s.CandidateID,
		s.Version,
		s.CreatedAt,
		s.UpdatedAt,
		keys,
		names,
		levels)
	return repository.Errors.Translate("create skillset", err)
}
