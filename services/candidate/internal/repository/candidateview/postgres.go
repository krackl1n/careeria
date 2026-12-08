package candidateview

import "github.com/krackl1n/careeria/postgres"

type PostgresReader struct{ client postgres.ExecutorProvider }

func NewPostgresReader(client postgres.ExecutorProvider) *PostgresReader {
	return &PostgresReader{client: client}
}
