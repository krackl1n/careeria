package app

import (
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/krackl1n/careeria/clock"
	"github.com/krackl1n/careeria/grpc/interceptor"
	grpcserver "github.com/krackl1n/careeria/grpc/server"
	"github.com/krackl1n/careeria/idgen"
	"github.com/krackl1n/careeria/metrics"
	attachmentcleanuprepo "github.com/krackl1n/careeria/services/communication/internal/repository/attachmentcleanup"
	communicationviewrepo "github.com/krackl1n/careeria/services/communication/internal/repository/communicationview"
	conversationrepo "github.com/krackl1n/careeria/services/communication/internal/repository/conversation"
	creationrequestrepo "github.com/krackl1n/careeria/services/communication/internal/repository/creationrequest"
	messagerepo "github.com/krackl1n/careeria/services/communication/internal/repository/message"
	outboxrepo "github.com/krackl1n/careeria/services/communication/internal/repository/outbox"
	reactionrepo "github.com/krackl1n/careeria/services/communication/internal/repository/reaction"
	readreceiptrepo "github.com/krackl1n/careeria/services/communication/internal/repository/readreceipt"
	sendoperationrepo "github.com/krackl1n/careeria/services/communication/internal/repository/sendoperation"
	conversationhandler "github.com/krackl1n/careeria/services/communication/internal/transport/grpc/conversation"
	messaginghandler "github.com/krackl1n/careeria/services/communication/internal/transport/grpc/messaging"
	conversationcase "github.com/krackl1n/careeria/services/communication/internal/usecase/conversation"
	messagingcase "github.com/krackl1n/careeria/services/communication/internal/usecase/messaging"
	"github.com/krackl1n/careeria/txmanager"
)

type App struct {
	dependencies        *Dependencies
	clock               clock.System
	ids                 idgen.UUID
	transactions        *txmanager.Manager[pgx.Tx]
	conversation        *conversationcase.Service
	messaging           *messagingcase.Service
	workflow            *messagingcase.SendWorkflow
	conversationHandler *conversationhandler.Handler
	messagingHandler    *messaginghandler.Handler
	grpcServer          *grpcserver.Server
	metrics             *metrics.Component
	grpcMetrics         *interceptor.Metrics
	conversations       *conversationrepo.PostgresRepository
	requests            *creationrequestrepo.PostgresRepository
	messages            *messagerepo.PostgresRepository
	operations          *sendoperationrepo.PostgresRepository
	receipts            *readreceiptrepo.PostgresRepository
	reactions           *reactionrepo.PostgresRepository
	view                *communicationviewrepo.PostgresRepository
	jobs                *attachmentcleanuprepo.PostgresRepository
	outbox              *outboxrepo.PostgresRepository
}

func New(d *Dependencies) (*App, error) {
	if d == nil || d.Postgres == nil || d.Logger == nil || d.Closer == nil || d.Authorizer == nil || d.Identities == nil || d.Contexts == nil || d.Files == nil {
		return nil, fmt.Errorf("communication postgres, logger, closer and integration adapters are required")
	}
	if err := d.Config.Validate(); err != nil {
		return nil, fmt.Errorf("validate communication app config: %w", err)
	}
	return &App{dependencies: d, clock: clock.New(), ids: idgen.NewUUID()}, nil
}
