package app

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/krackl1n/careeria/postgres"
)

type readOnly struct{ Client *postgres.Client }

func (r readOnly) Begin(ctx context.Context) (pgx.Tx, error) {
	return r.Client.Pool().BeginTx(ctx, pgx.TxOptions{
		IsoLevel:   pgx.RepeatableRead,
		AccessMode: pgx.ReadOnly,
	})
}
