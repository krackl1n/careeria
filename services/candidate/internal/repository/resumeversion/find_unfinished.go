package resumeversion

import (
	"context"
	"time"

	errorsdomain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

// FindUnfinished is a bounded reconciliation batch, including archived owners.
// Network reconciliation happens after rows are released, then CAS rechecks state.
func (r *PostgresRepository) FindUnfinished(ctx context.Context, before time.Time, limit int) ([]*domain.Version, error) {
	if before.IsZero() || limit < 1 || limit > 100 {
		return nil, errorsdomain.ErrInvalid
	}
	rows, err := r.client.Executor(ctx).Query(ctx, "SELECT "+columns+" FROM public.resume_versions t WHERE t.status IN ('UPLOADING','CHECKING') AND t.updated_at<=$1 ORDER BY t.updated_at,t.id LIMIT $2", before, limit)
	if err != nil {
		return nil, pgutil.Error("find unfinished uploads", err)
	}
	defer rows.Close()
	result := []*domain.Version{}
	for rows.Next() {
		m, err := scan(rows)
		if err != nil {
			return nil, err
		}
		entity, err := toDomain(m)
		if err != nil {
			return nil, err
		}
		result = append(result, entity)
	}
	return result, pgutil.Error("find unfinished uploads", rows.Err())
}
