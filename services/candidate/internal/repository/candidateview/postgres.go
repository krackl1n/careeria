package candidateview

import (
	"github.com/krackl1n/careeria/postgres"
	ports "github.com/krackl1n/careeria/services/candidate/internal/ports/repository"
)

type PostgresReader struct{ client postgres.ExecutorProvider }

func NewPostgresReader(client postgres.ExecutorProvider) *PostgresReader {
	return &PostgresReader{client: client}
}

var _ ports.ProfileReader = (*PostgresReader)(nil)
