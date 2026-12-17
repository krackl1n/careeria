package messaging

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/communication/internal/domain/attachment"
	"github.com/krackl1n/careeria/services/communication/internal/domain/policy"
	"github.com/krackl1n/careeria/services/communication/internal/domain/reservation"
	"github.com/krackl1n/careeria/services/communication/internal/usecase/apperr"
)

type FileBindings interface {
	Bind(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, reservation.Reservation) (attachment.Binding, error)
	ReleaseReserved(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, reservation.Reservation) (*attachment.Attachment, error)
}

type SendWorkflow struct {
	conversations ConversationRepository
	messages      MessageWriter
	operations    SendOperationRepository
	view          MessageViewReader
	receipts      ReadReceiptRepository
	outbox        OutboxRepository
	transactions  TransactionManager
	authorizer    Authorizer
	files         FileBindings
	clock         Clock
	ids           IDGenerator
	encoder       EventEncoder
	limits        policy.Messaging
}

func NewSendWorkflow(
	conversations ConversationRepository,
	messages MessageWriter,
	operations SendOperationRepository,
	view MessageViewReader,
	receipts ReadReceiptRepository,
	outbox OutboxRepository,
	transactions TransactionManager,
	authorizer Authorizer,
	files FileBindings,
	clock Clock,
	ids IDGenerator,
	encoder EventEncoder,
	limits policy.Messaging,
) (*SendWorkflow, error) {
	if conversations == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "messaging dependency conversations is required", nil)
	}

	if messages == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "messaging dependency messages is required", nil)
	}

	if view == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "send workflow view is required", nil)
	}

	if operations == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "messaging dependency operations is required", nil)
	}

	if receipts == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "messaging dependency receipts is required", nil)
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

	if files == nil {
		return nil, apperr.New(apperr.Internal, "communication_dependency_missing", "messaging dependency files is required", nil)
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

	if err := limits.Validate(); err != nil {
		return nil, apperr.New(apperr.Internal, "communication_policy_invalid", "invalid communication policy", err)
	}

	return &SendWorkflow{
		conversations: conversations,
		messages:      messages,
		operations:    operations,
		view:          view,
		receipts:      receipts,
		outbox:        outbox,
		transactions:  transactions,
		authorizer:    authorizer,
		files:         files,
		clock:         clock,
		ids:           ids,
		encoder:       encoder,
		limits:        limits,
	}, nil
}
