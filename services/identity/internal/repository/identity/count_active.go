package identity

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/identity/internal/domain/identity"
)

var ErrDirectoryUnavailable = errors.New("identity directory storage unavailable")

func (r *PostgresRepository) CountActive(ctx context.Context, ids []domain.ID) (int, error) {
	values := make([]uuid.UUID, len(ids))
	for i, id := range ids {
		values[i] = id.UUID()
	}
	const query = `SELECT count(*) FROM public.identities WHERE id = ANY($1::uuid[]) AND status = $2 AND deleted_at IS NULL`
	var count int
	if err := r.client.Executor(ctx).QueryRow(ctx, query, values, domain.StatusActive).Scan(&count); err != nil {
		return 0, (postgres.ErrorMapping{Unavailable: ErrDirectoryUnavailable, Canceled: context.Canceled, Deadline: context.DeadlineExceeded}).Translate("count active identities", err)
	}
	return count, nil
}
