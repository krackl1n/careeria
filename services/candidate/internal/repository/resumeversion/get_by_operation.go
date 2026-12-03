package resumeversion

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

func (r *PostgresRepository) GetByOperation(ctx context.Context, id uuid.UUID) (*domain.Version, error) {
	m, err := scan(r.client.Executor(ctx).QueryRow(ctx, "SELECT "+columns+" FROM public.resume_versions t WHERE t.operation_id=$1", id))
	if err != nil {
		return nil, err
	}
	return toDomain(m)
}
