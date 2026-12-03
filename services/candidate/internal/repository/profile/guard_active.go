package profile

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	errorsdomain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
	"github.com/krackl1n/careeria/txmanager"
)

// GuardActive must be the first write in an outer use-case transaction. Its row
// lock lasts through all child CAS writes and outbox until commit or rollback.
func (r *PostgresRepository) GuardActive(ctx context.Context, id, identityID uuid.UUID, expected int64, now time.Time) (int64, error) {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return 0, errorsdomain.ErrTransactionRequired
	}
	if id == uuid.Nil || identityID == uuid.Nil || expected < 1 || now.IsZero() {
		return 0, errorsdomain.ErrInvalid
	}
	var version int64
	err := r.client.Executor(ctx).QueryRow(ctx, `UPDATE public.candidate_profiles SET version=version+1,updated_at=$4 WHERE id=$1 AND identity_id=$2 AND version=$3 AND lifecycle='ACTIVE' AND updated_at<=$4 RETURNING version`, id, identityID, expected, now).Scan(&version)
	if err == pgx.ErrNoRows {
		return 0, errorsdomain.ErrConflict
	}
	return version, pgutil.Error("guard active profile", err)
}
