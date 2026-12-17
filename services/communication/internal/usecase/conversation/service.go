package conversation

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/communication/internal/domain/access"
	"github.com/krackl1n/careeria/services/communication/internal/domain/policy"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readreceipt"
	"github.com/krackl1n/careeria/services/communication/internal/usecase/apperr"
)

type Authorizer interface {
	Authorize(context.Context, uuid.UUID, access.Resource, access.Action) error
}

type Clock interface{ Now() time.Time }
type IDGenerator interface{ New() uuid.UUID }
type EventEncoder interface{ Encode(any) ([]byte, error) }
type RequestHasher interface{ Hash(...any) (string, error) }
type IdentityDirectory interface {
	RequireActive(context.Context, []uuid.UUID) error
}

type ContextAuthority interface {
	CheckParticipants(context.Context, uuid.UUID, access.Resource, []uuid.UUID) error
}

type CreationRetry interface {
	Do(context.Context, func(context.Context) error) error
}

type ReadReceiptRepository interface {
	Get(context.Context, uuid.UUID, uuid.UUID) (*readreceipt.ReadReceipt, error)
}

type Service struct {
	conversations ConversationRepository
	requests      CreationRequestRepository
	view          ConversationViewRepository
	receipts      ReadReceiptRepository
	outbox        OutboxRepository
	transactions  TransactionManager
	authorizer    Authorizer
	identities    IdentityDirectory
	contexts      ContextAuthority
	clock         Clock
	ids           IDGenerator
	encoder       EventEncoder
	hasher        RequestHasher
	creationRetry CreationRetry
	limits        policy.Conversation
}

func NewService(
	conversations ConversationRepository,
	requests CreationRequestRepository,
	view ConversationViewRepository,
	receipts ReadReceiptRepository,
	outbox OutboxRepository,
	transactions TransactionManager,
	authorizer Authorizer,
	identities IdentityDirectory,
	contexts ContextAuthority,
	clock Clock,
	ids IDGenerator,
	encoder EventEncoder,
	hasher RequestHasher,
	creationRetry CreationRetry,
	limits policy.Conversation,
) (*Service, error) {
	if conversations == nil {
		return nil, apperr.New(
			apperr.Internal,
			"communication_dependency_missing",
			"conversation dependency conversations is required",
			nil,
		)
	}

	if requests == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "conversation dependency requests is required", nil)
	}

	if view == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "conversation dependency view is required", nil)
	}

	if receipts == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "conversation dependency receipts is required", nil)
	}

	if outbox == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "conversation dependency outbox is required", nil)
	}

	if transactions == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "conversation dependency transactions is required", nil)
	}

	if authorizer == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "conversation dependency authorizer is required", nil)
	}

	if identities == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "conversation dependency identities is required", nil)
	}

	if contexts == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "conversation dependency contexts is required", nil)
	}

	if clock == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "conversation dependency clock is required", nil)
	}

	if ids == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "conversation dependency ids is required", nil)
	}

	if encoder == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "conversation dependency encoder is required", nil)
	}

	if hasher == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "conversation dependency hasher is required", nil)
	}

	if creationRetry == nil {
		return nil, apperr.New(
			apperr.Internal,
			"communication_dependency_missing",
			"conversation dependency creationRetry is required",
			nil,
		)
	}

	if err := limits.Validate(); err != nil {
		return nil, apperr.New(apperr.Internal, "communication_policy_invalid", "invalid communication policy", err)
	}

	return &Service{
		conversations: conversations,
		requests:      requests,
		view:          view,
		receipts:      receipts,
		outbox:        outbox,
		transactions:  transactions,
		authorizer:    authorizer,
		identities:    identities,
		contexts:      contexts,
		clock:         clock,
		ids:           ids,
		encoder:       encoder,
		hasher:        hasher,
		creationRetry: creationRetry,
		limits:        limits,
	}, nil
}
