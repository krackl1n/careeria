package skillset

import (
	"context"

	errorsdomain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func (r *PostgresRepository) Create(ctx context.Context, entity *domain.SkillSet) error {
	if entity == nil {
		return errorsdomain.ErrInvalid
	}
	s := entity.Snapshot()
	if s.Version != 1 {
		return errorsdomain.ErrInvalid
	}
	args, err := values(s)
	if err != nil {
		return err
	}
	_, err = r.client.Executor(ctx).Exec(ctx, `WITH inserted AS (INSERT INTO public.candidate_skill_sets(candidate_id,version,created_at,updated_at) VALUES($1,$2,$3,$4) RETURNING candidate_id) INSERT INTO public.candidate_skills(candidate_id,skill_key,display_name,self_assessed_level) SELECT candidate_id,x."Key",x."DisplayName",x."SelfAssessedLevel" FROM inserted CROSS JOIN jsonb_to_recordset($5::jsonb) AS x("Key" text,"DisplayName" text,"SelfAssessedLevel" text)`, args...)
	return pgutil.Error("create skillset", err)
}
