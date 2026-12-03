package pgutil

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/krackl1n/careeria/postgres"
)

type ReadOnly struct{ Client *postgres.Client }

func (r ReadOnly) Begin(ctx context.Context) (pgx.Tx, error) {
	return r.Client.Pool().BeginTx(ctx, pgx.TxOptions{
		IsoLevel:   pgx.RepeatableRead,
		AccessMode: pgx.ReadOnly,
	})
}
