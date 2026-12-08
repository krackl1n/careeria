package profile

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/krackl1n/careeria/apperr"
	errorsdomain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) GuardActive(ctx context.Context, id, identityID uuid.UUID, expected int64, now time.Time) (int64, error) {
	const guardActiveQuery = `
UPDATE public.candidate_profiles
SET VERSION = VERSION + 1,
                        updated_at = $4
WHERE id = $1
    AND identity_id = $2
    AND VERSION = $3
    AND lifecycle = 'ACTIVE'
    AND updated_at <= $4 RETURNING VERSION
`

	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return 0, apperr.Wrap("profile.GuardActive", errorsdomain.ErrTransactionRequired)
	}

	if id == uuid.Nil || identityID == uuid.Nil || expected < 1 || now.IsZero() {
		return 0, apperr.Wrap("profile.GuardActive", errorsdomain.ErrInvalid)
	}

	var version int64
	err := r.client.Executor(ctx).QueryRow(ctx, guardActiveQuery, id, identityID, expected, now).Scan(&version)
	if err == pgx.ErrNoRows {
		return 0, apperr.Wrap("profile.GuardActive", errorsdomain.ErrConflict)
	}

	return version, repository.Errors.Translate("guard active profile", err)
}
