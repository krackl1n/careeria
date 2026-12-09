package skillset

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	errorsdomain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
)

func (r *PostgresRepository) Update(ctx context.Context, entity *domain.SkillSet, expected int64) error {
	const updateQuery = `
WITH updated AS
    (UPDATE public.candidate_skill_sets
     SET VERSION = $2,
                   updated_at = $4
     WHERE candidate_id = $1
         AND created_at = $3
         AND VERSION = $8 RETURNING candidate_id),
     items AS
    (SELECT *
     FROM UNNEST($5::text[],$6::text[],$7::text[]) AS item(skill_key, display_name, LEVEL)),
     removed AS
    (DELETE
     FROM public.candidate_skills s USING updated u
     WHERE s.candidate_id = u.candidate_id
         AND NOT EXISTS
             (SELECT 1
              FROM items
              WHERE skill_key = s.skill_key)),
     saved AS
    (INSERT INTO public.candidate_skills(candidate_id, skill_key, display_name, self_assessed_level) SELECT u.candidate_id,
                                                                                                            i.skill_key,
                                                                                                            i.display_name,
                                                                                                            i.level
     FROM updated u
     CROSS JOIN items i ON CONFLICT(candidate_id, skill_key) DO UPDATE
     SET display_name = EXCLUDED.display_name,
         self_assessed_level = EXCLUDED.self_assessed_level)
SELECT EXISTS
    (SELECT 1
     FROM updated)
`

	if entity == nil || expected < 1 {
		return apperr.Wrap("skillset.Update", errorsdomain.ErrInvalid)
	}

	s := (*entity)
	if s.Version-1 != expected {
		return apperr.Wrap("skillset.Update", errorsdomain.ErrConflict)
	}

	keys := make([]string, len(s.Skills))
	names := make([]string, len(s.Skills))
	levels := make([]string, len(s.Skills))
	for i, skill := range s.Skills {
		keys[i] = skill.Key
		names[i] = skill.DisplayName
		levels[i] = string(skill.SelfAssessedLevel)
	}

	var updated bool
	err := r.client.Executor(ctx).QueryRow(ctx, updateQuery, s.CandidateID,
		s.Version,
		s.CreatedAt,
		s.UpdatedAt,
		keys,
		names,
		levels,
		expected).Scan(&updated)
	if err != nil {
		return repository.Errors.Translate("update skillset", err)
	}

	if !updated {
		return apperr.Wrap("skillset.Update", errorsdomain.ErrConflict)
	}

	return nil
}
