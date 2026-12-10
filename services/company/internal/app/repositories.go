package app

import (
	"github.com/jackc/pgx/v5"

	auditrepo "github.com/krackl1n/careeria/services/company/internal/repository/audit"
	companyrepo "github.com/krackl1n/careeria/services/company/internal/repository/company"
	companyviewrepo "github.com/krackl1n/careeria/services/company/internal/repository/companyview"
	creationrequestrepo "github.com/krackl1n/careeria/services/company/internal/repository/creationrequest"
	invitationrepo "github.com/krackl1n/careeria/services/company/internal/repository/invitation"
	memberrepo "github.com/krackl1n/careeria/services/company/internal/repository/member"
	outboxrepo "github.com/krackl1n/careeria/services/company/internal/repository/outbox"
	verificationrepo "github.com/krackl1n/careeria/services/company/internal/repository/verification"
	"github.com/krackl1n/careeria/txmanager"
)

func (a *App) Companies() *companyrepo.PostgresRepository {
	if a.companies == nil {
		a.companies = companyrepo.NewPostgresRepository(a.dependencies.Postgres)
	}

	return a.companies
}

func (a *App) Members() *memberrepo.PostgresRepository {
	if a.members == nil {
		a.members = memberrepo.NewPostgresRepository(a.dependencies.Postgres)
	}

	return a.members
}

func (a *App) Invitations() *invitationrepo.PostgresRepository {
	if a.invitations == nil {
		a.invitations = invitationrepo.NewPostgresRepository(a.dependencies.Postgres)
	}

	return a.invitations
}

func (a *App) Verifications() *verificationrepo.PostgresRepository {
	if a.verifications == nil {
		a.verifications = verificationrepo.NewPostgresRepository(a.dependencies.Postgres)
	}

	return a.verifications
}

func (a *App) CreationRequests() *creationrequestrepo.PostgresRepository {
	if a.receipts == nil {
		a.receipts = creationrequestrepo.NewPostgresRepository(a.dependencies.Postgres)
	}

	return a.receipts
}

func (a *App) CompanyView() *companyviewrepo.PostgresRepository {
	if a.view == nil {
		a.view = companyviewrepo.NewPostgresRepository(a.dependencies.Postgres)
	}

	return a.view
}

func (a *App) Audit() *auditrepo.PostgresRepository {
	if a.audit == nil {
		a.audit = auditrepo.NewPostgresRepository(a.dependencies.Postgres)
	}

	return a.audit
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
