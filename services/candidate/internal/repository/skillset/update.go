package skillset

import (
	"context"

	errorsdomain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func (r *PostgresRepository) Update(ctx context.Context, entity *domain.SkillSet, expected int64) error {
	if entity == nil || expected < 1 {
		return errorsdomain.ErrInvalid
	}
	s := entity.Snapshot()
	if s.Version-1 != expected {
		return errorsdomain.ErrConflict
	}
	args, err := values(s)
	if err != nil {
		return err
	}
	args = append(args, expected)
	var updated bool
	err = r.client.Executor(ctx).QueryRow(ctx, `WITH updated AS (UPDATE public.candidate_skill_sets SET version=$2,updated_at=$4 WHERE candidate_id=$1 AND created_at=$3 AND version=$6 RETURNING candidate_id),items AS (SELECT * FROM jsonb_to_recordset($5::jsonb) AS x("Key" text,"DisplayName" text,"SelfAssessedLevel" text)),removed AS (DELETE FROM public.candidate_skills s USING updated u WHERE s.candidate_id=u.candidate_id AND NOT EXISTS(SELECT 1 FROM items WHERE "Key"=s.skill_key)),saved AS (INSERT INTO public.candidate_skills(candidate_id,skill_key,display_name,self_assessed_level) SELECT u.candidate_id,i."Key",i."DisplayName",i."SelfAssessedLevel" FROM updated u CROSS JOIN items i ON CONFLICT(candidate_id,skill_key) DO UPDATE SET display_name=EXCLUDED.display_name,self_assessed_level=EXCLUDED.self_assessed_level) SELECT EXISTS(SELECT 1 FROM updated)`, args...).Scan(&updated)
	if err != nil {
		return pgutil.Error("update skillset", err)
	}
	if !updated {
		return errorsdomain.ErrConflict
	}
	return nil
}
