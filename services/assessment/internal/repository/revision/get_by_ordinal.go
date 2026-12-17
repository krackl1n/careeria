package revision

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) GetByOrdinal(ctx context.Context, templateID uuid.UUID, ordinal uint32) (*domain.Revision, error) {
	const query = `SELECT id FROM public.template_revisions WHERE template_id=$1 AND ordinal=$2`
	var id uuid.UUID
	if err := r.client.Executor(ctx).QueryRow(ctx, query, templateID, ordinal).Scan(&id); err != nil {
		return nil, repository.Errors.Translate("revision.GetByOrdinal", err)
	}
	return r.GetByID(ctx, id)
}
