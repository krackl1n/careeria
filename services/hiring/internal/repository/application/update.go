package application

import (
	"context"
	"fmt"

	domain "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	"github.com/krackl1n/careeria/services/hiring/internal/repository"
)

func (r *PostgresRepository) Update(ctx context.Context, entity *domain.JobApplication, expected int64) error {
	if entity == nil || expected < 1 || len(entity.History) == 0 {
		return fmt.Errorf("application.Update: %w", repository.ErrInvalid)
	}
	if entity.Version-1 != expected {
		return fmt.Errorf("application.Update: %w", domain.ErrVersionConflict)
	}
	transition := entity.History[len(entity.History)-1]
	if transition.ToStage != entity.CurrentStage || !transition.ChangedAt.Equal(entity.UpdatedAt) {
		return fmt.Errorf("application.Update: %w", repository.ErrInvalid)
	}
	const query = `
WITH updated AS (
 UPDATE public.applications
 SET current_stage=$4, version=$5, updated_at=$7
 WHERE id=$1 AND vacancy_id=$2 AND candidate_id=$3
  AND created_at=$6 AND version=$8 AND current_stage=$10
 RETURNING id, version
)
INSERT INTO public.stage_transitions (
 id, application_id, ordinal, from_stage, to_stage, actor_id, reason, occurred_at
)
SELECT $9, id, version, $10, $11, $12, $13, $14
FROM updated
`
	tag, err := r.client.Executor(ctx).Exec(
		ctx,
		query,
		entity.ID,
		entity.VacancyID,
		entity.CandidateID,
		string(entity.CurrentStage),
		entity.Version,
		entity.CreatedAt,
		entity.UpdatedAt,
		expected,
		transition.ID,
		string(transition.FromStage),
		string(transition.ToStage),
		transition.ChangedBy,
		transition.Reason,
		transition.ChangedAt,
	)
	if err != nil {
		return databaseErrors.Translate("application.Update", err)
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("application.Update: %w", domain.ErrVersionConflict)
	}
	return nil
}
