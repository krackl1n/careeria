package attachmentcleanup

import (
	"context"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain/attachmentcleanup"
)

func (r *PostgresRepository) Create(ctx context.Context, e *domain.Job) error {
	return r.CreateMany(ctx, []*domain.Job{e})
}
