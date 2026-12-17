package messaging

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/communication/internal/domain/access"
	"github.com/krackl1n/careeria/services/communication/internal/domain/attachment"
	"github.com/krackl1n/careeria/services/communication/internal/domain/policy"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/communication/internal/domain/sendoperation"
	"github.com/krackl1n/careeria/services/communication/internal/usecase/apperr"
)

type Authorizer interface {
	Authorize(context.Context, uuid.UUID, access.Resource, access.Action) error
}

type Clock interface{ Now() time.Time }
type IDGenerator interface{ New() uuid.UUID }
type EventEncoder interface{ Encode(any) ([]byte, error) }
type RequestHasher interface {
	HashSend(uuid.UUID, uuid.UUID, string, []uuid.UUID, uuid.UUID) (string, error)
}

type CreationRetry interface {
	Do(context.Context, func(context.Context) error) error
}

type SendProcessor interface {
	Resume(context.Context, uuid.UUID) (*sendoperation.Operation, readmodel.Message, int64, error)
}

type DownloadProvider interface {
	Download(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, attachment.Attachment) (attachment.Download, error)
}

type Service struct {
	conversations ConversationRepository
	messages      MessageRepository
	operations    SendIntentRepository
	receipts      ReadReceiptRepository
	reactions     ReactionRepository
	view          MessageViewRepository
	jobs          AttachmentCleanupRepository
	outbox        OutboxRepository
	transactions  TransactionManager
	authorizer    Authorizer
	downloads     DownloadProvider
	processor     SendProcessor
	creationRetry CreationRetry
	clock         Clock
	ids           IDGenerator
	encoder       EventEncoder
	hasher        RequestHasher
	limits        policy.Messaging
}

func NewService(
	conversations ConversationRepository,
	messages MessageRepository,
	operations SendIntentRepository,
	receipts ReadReceiptRepository,
	reactions ReactionRepository,
	view MessageViewRepository,
	jobs AttachmentCleanupRepository,
	outbox OutboxRepository,
	transactions TransactionManager,
	authorizer Authorizer,
	downloads DownloadProvider,
	processor SendProcessor,
	creationRetry CreationRetry,
	clock Clock,
	ids IDGenerator,
	encoder EventEncoder,
	hasher RequestHasher,
	limits policy.Messaging,
) (*Service, error) {
	if conversations == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "messaging dependency conversations is required", nil)
	}

	if messages == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "messaging dependency messages is required", nil)
	}

	if operations == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "messaging dependency operations is required", nil)
	}

	if receipts == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "messaging dependency receipts is required", nil)
	}

	if reactions == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "messaging dependency reactions is required", nil)
	}

	if view == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "messaging dependency view is required", nil)
	}

	if jobs == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "messaging dependency jobs is required", nil)
	}

	if outbox == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "messaging dependency outbox is required", nil)
	}

	if transactions == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "messaging dependency transactions is required", nil)
	}

	if authorizer == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "messaging dependency authorizer is required", nil)
	}

	if downloads == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "messaging dependency downloads is required", nil)
	}

	if creationRetry == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "messaging creation retry is required", nil)
	}

	if processor == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "messaging dependency processor is required", nil)
	}

	if clock == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "messaging dependency clock is required", nil)
	}

	if ids == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "messaging dependency ids is required", nil)
	}

	if encoder == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "messaging dependency encoder is required", nil)
	}

	if hasher == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "messaging dependency hasher is required", nil)
	}

	if err := limits.Validate(); err != nil {
		return nil, apperr.New(apperr.Internal, "communication_policy_invalid", "invalid communication policy", err)
	}

	return &Service{
		conversations: conversations,
		messages:      messages,
		operations:    operations,
		receipts:      receipts,
		reactions:     reactions,
		view:          view,
		jobs:          jobs,
		outbox:        outbox,
		transactions:  transactions,
		authorizer:    authorizer,
		downloads:     downloads,
		processor:     processor,
		creationRetry: creationRetry,
		clock:         clock,
		ids:           ids,
		encoder:       encoder,
		hasher:        hasher,
		limits:        limits,
	}, nil
}
