package resumepreference

import (
	"github.com/krackl1n/careeria/postgres"
	ports "github.com/krackl1n/careeria/services/candidate/internal/ports/repository"
)

type PostgresRepository struct{ client postgres.ExecutorProvider }

func NewPostgresRepository(client postgres.ExecutorProvider) *PostgresRepository {
	return &PostgresRepository{client: client}
}

var _ ports.ResumePreference = (*PostgresRepository)(nil)
