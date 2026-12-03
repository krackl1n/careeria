package candidateview

import (
	"context"

	"github.com/krackl1n/careeria/postgres"
)

type TransactionManager interface {
	Do(context.Context, func(context.Context) error) error
}

type PostgresReader struct {
	client       postgres.ExecutorProvider
	transactions TransactionManager
}

func NewPostgresReader(client postgres.ExecutorProvider, transactions TransactionManager) *PostgresReader {
	return &PostgresReader{
		client:       client,
		transactions: transactions,
	}
}
