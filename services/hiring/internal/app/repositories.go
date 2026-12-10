package app

import (
	"github.com/jackc/pgx/v5"
	applicationrepo "github.com/krackl1n/careeria/services/hiring/internal/repository/application"
	interviewrepo "github.com/krackl1n/careeria/services/hiring/internal/repository/interview"
	offerrepo "github.com/krackl1n/careeria/services/hiring/internal/repository/offer"
	outboxrepo "github.com/krackl1n/careeria/services/hiring/internal/repository/outbox"
	"github.com/krackl1n/careeria/txmanager"
)

func (a *App) Applications() *applicationrepo.PostgresRepository {
	if a.applications == nil {
		a.applications = applicationrepo.NewPostgresRepository(a.dependencies.PostgresClient)
	}
	return a.applications
}

func (a *App) Interviews() *interviewrepo.PostgresRepository {
	if a.interviews == nil {
		a.interviews = interviewrepo.NewPostgresRepository(a.dependencies.PostgresClient)
	}
	return a.interviews
}

func (a *App) Offers() *offerrepo.PostgresRepository {
	if a.offers == nil {
		a.offers = offerrepo.NewPostgresRepository(a.dependencies.PostgresClient)
	}
	return a.offers
}

func (a *App) Outbox() *outboxrepo.PostgresRepository {
	if a.outbox == nil {
		a.outbox = outboxrepo.NewPostgresRepository(a.dependencies.PostgresClient)
	}
	return a.outbox
}

func (a *App) Transactions() *txmanager.Manager[pgx.Tx] {
	if a.transactions == nil {
		a.transactions = txmanager.New[pgx.Tx](a.dependencies.PostgresClient)
	}
	return a.transactions
}
