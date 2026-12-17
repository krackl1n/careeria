package attachmentcleanup

import (
	"context"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain/attachmentcleanup"
)

func (r *PostgresRepository) Update(ctx context.Context, e *domain.Job, expected int64) error {
	return r.UpdateMany(ctx, []*domain.Job{e}, []int64{expected})
}
