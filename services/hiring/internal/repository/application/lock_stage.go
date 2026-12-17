package application

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
)

func (r *PostgresRepository) LockStage(ctx context.Context, id uuid.UUID) (domain.PipelineStage, error) {
	const query = `
SELECT current_stage
FROM public.applications
WHERE id = $1
FOR UPDATE
`
	var stage domain.PipelineStage
	err := r.client.Executor(ctx).QueryRow(ctx, query, id).Scan(&stage)
	return stage, databaseErrors.Translate("application.LockStage", err)
}
