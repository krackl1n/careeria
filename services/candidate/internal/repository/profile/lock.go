package profile

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	errorsdomain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	"github.com/krackl1n/careeria/txmanager"
)

// Lock serializes technical reconciliation with profile commands without changing
// the profile version. User child mutations must use GuardActive instead.
func (r *PostgresRepository) Lock(ctx context.Context, id uuid.UUID) (*domain.Profile, error) {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return nil, errorsdomain.ErrTransactionRequired
	}
	m, err := scan(r.client.Executor(ctx).QueryRow(ctx, "SELECT "+columns+" FROM public.candidate_profiles t WHERE t.id=$1 FOR UPDATE OF t", id))
	if err != nil {
		return nil, err
	}
	return toDomain(m)
}
