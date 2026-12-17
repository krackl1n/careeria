package repository

import (
	"context"
	"fmt"

	pgx "github.com/jackc/pgx/v5"

	"github.com/krackl1n/careeria/txmanager"
)

func RequireTransaction(ctx context.Context, operation string) error {
	if tx, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok || tx == nil {
		return fmt.Errorf("%s: %w", operation, ErrTransactionRequired)
	}

	return nil
}
