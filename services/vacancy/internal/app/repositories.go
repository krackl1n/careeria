package app

import (
	"github.com/jackc/pgx/v5"
	creationrepo "github.com/krackl1n/careeria/services/vacancy/internal/repository/creationrequest"
	outboxrepo "github.com/krackl1n/careeria/services/vacancy/internal/repository/outbox"
	vacancyrepo "github.com/krackl1n/careeria/services/vacancy/internal/repository/vacancy"
	"github.com/krackl1n/careeria/txmanager"
)

func (a *App) Vacancies() *vacancyrepo.PostgresRepository {
	if a.vacancies == nil {
		a.vacancies = vacancyrepo.NewPostgresRepository(a.dependencies.Postgres)
	}

	return a.vacancies
}

func (a *App) Outbox() *outboxrepo.PostgresRepository {
	if a.outbox == nil {
		a.outbox = outboxrepo.NewPostgresRepository(a.dependencies.Postgres)
	}

	return a.outbox
}

func (a *App) Transactions() *txmanager.Manager[pgx.Tx] {
	if a.transactions == nil {
		a.transactions = txmanager.New[pgx.Tx](a.dependencies.Postgres)
	}

	return a.transactions
}

func (a *App) CreationRequests() *creationrepo.PostgresRepository {
	if a.requests == nil {
		a.requests = creationrepo.NewPostgresRepository(a.dependencies.Postgres)
	}
	return a.requests
}
