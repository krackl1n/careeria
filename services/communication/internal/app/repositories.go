package app

import (
	"github.com/jackc/pgx/v5"
	attachmentcleanuprepo "github.com/krackl1n/careeria/services/communication/internal/repository/attachmentcleanup"
	communicationviewrepo "github.com/krackl1n/careeria/services/communication/internal/repository/communicationview"
	conversationrepo "github.com/krackl1n/careeria/services/communication/internal/repository/conversation"
	creationrequestrepo "github.com/krackl1n/careeria/services/communication/internal/repository/creationrequest"
	messagerepo "github.com/krackl1n/careeria/services/communication/internal/repository/message"
	outboxrepo "github.com/krackl1n/careeria/services/communication/internal/repository/outbox"
	reactionrepo "github.com/krackl1n/careeria/services/communication/internal/repository/reaction"
	readreceiptrepo "github.com/krackl1n/careeria/services/communication/internal/repository/readreceipt"
	sendoperationrepo "github.com/krackl1n/careeria/services/communication/internal/repository/sendoperation"
	"github.com/krackl1n/careeria/txmanager"
)

func (a *App) Conversations() *conversationrepo.PostgresRepository {
	if a.conversations == nil {
		a.conversations = conversationrepo.NewPostgresRepository(a.dependencies.Postgres)
	}
	return a.conversations
}
func (a *App) CreationRequests() *creationrequestrepo.PostgresRepository {
	if a.requests == nil {
		a.requests = creationrequestrepo.NewPostgresRepository(a.dependencies.Postgres)
	}
	return a.requests
}
func (a *App) Messages() *messagerepo.PostgresRepository {
	if a.messages == nil {
		a.messages = messagerepo.NewPostgresRepository(a.dependencies.Postgres)
	}
	return a.messages
}
func (a *App) SendOperations() *sendoperationrepo.PostgresRepository {
	if a.operations == nil {
		a.operations = sendoperationrepo.NewPostgresRepository(a.dependencies.Postgres)
	}
	return a.operations
}
func (a *App) ReadReceipts() *readreceiptrepo.PostgresRepository {
	if a.receipts == nil {
		a.receipts = readreceiptrepo.NewPostgresRepository(a.dependencies.Postgres)
	}
	return a.receipts
}
func (a *App) Reactions() *reactionrepo.PostgresRepository {
	if a.reactions == nil {
		a.reactions = reactionrepo.NewPostgresRepository(a.dependencies.Postgres)
	}
	return a.reactions
}
func (a *App) View() *communicationviewrepo.PostgresRepository {
	if a.view == nil {
		a.view = communicationviewrepo.NewPostgresRepository(a.dependencies.Postgres)
	}
	return a.view
}
func (a *App) CleanupJobs() *attachmentcleanuprepo.PostgresRepository {
	if a.jobs == nil {
		a.jobs = attachmentcleanuprepo.NewPostgresRepository(a.dependencies.Postgres)
	}
	return a.jobs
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
