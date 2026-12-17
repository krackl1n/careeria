package application

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	domain "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
)

func (r *PostgresRepository) History(ctx context.Context, id uuid.UUID) ([]domain.StageTransition, error) {
	const query = `
SELECT id, from_stage, to_stage, actor_id, reason, occurred_at
FROM public.stage_transitions
WHERE application_id=$1
ORDER BY ordinal
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, id)
	if err != nil {
		return nil, databaseErrors.Translate("application.History", err)
	}
	defer rows.Close()
	history := make([]domain.StageTransition, 0)
	for rows.Next() {
		var item domain.StageTransition
		var from pgtype.Text
		var reason pgtype.Text
		if err := rows.Scan(
			&item.ID,
			&from,
			&item.ToStage,
			&item.ChangedBy,
			&reason,
			&item.ChangedAt,
		); err != nil {
			return nil, databaseErrors.Translate("application.History", err)
		}
		item.FromStage = domain.PipelineStage(from.String)
		item.Reason = reason.String
		history = append(history, item)
	}
	if err := rows.Err(); err != nil {
		return nil, databaseErrors.Translate("application.History", err)
	}
	return history, nil
}
