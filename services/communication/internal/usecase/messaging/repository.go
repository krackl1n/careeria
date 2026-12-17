package messaging

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/communication/internal/domain/attachmentcleanup"
	"github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
	"github.com/krackl1n/careeria/services/communication/internal/domain/message"
	"github.com/krackl1n/careeria/services/communication/internal/domain/reaction"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readreceipt"
	"github.com/krackl1n/careeria/services/communication/internal/domain/sendoperation"
)

type ConversationRepository interface {
	GetByID(context.Context, uuid.UUID) (*conversation.Conversation, error)
	Lock(context.Context, uuid.UUID) (*conversation.Conversation, error)
	Update(context.Context, *conversation.Conversation, int64) error
}

type MessageWriter interface {
	Create(context.Context, *message.Message, uuid.UUID) error
	GetByID(context.Context, uuid.UUID) (*message.Message, error)
}

type MessageRepository interface {
	GetByID(context.Context, uuid.UUID) (*message.Message, error)
	Lock(context.Context, uuid.UUID) (*message.Message, error)
	Update(context.Context, *message.Message, int64) error
}

type SendIntentRepository interface {
	Create(context.Context, *sendoperation.Operation) error
	GetByID(context.Context, uuid.UUID) (*sendoperation.Operation, error)
}

type SendOperationRepository interface {
	GetByID(context.Context, uuid.UUID) (*sendoperation.Operation, error)
	Lock(context.Context, uuid.UUID) (*sendoperation.Operation, error)
	Update(context.Context, *sendoperation.Operation, int64) error
}

type ReadReceiptRepository interface {
	Get(context.Context, uuid.UUID, uuid.UUID) (*readreceipt.ReadReceipt, error)
	Save(context.Context, *readreceipt.ReadReceipt) (bool, error)
}

type ReactionRepository interface {
	Get(context.Context, uuid.UUID, uuid.UUID, string) (*reaction.Reaction, error)
	Create(context.Context, *reaction.Reaction) (bool, error)
	Delete(context.Context, uuid.UUID, uuid.UUID, string) (bool, error)
}

type MessageViewReader interface {
	GetMessage(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) (readmodel.Message, error)
}

type MessageViewRepository interface {
	MessageViewReader
	ListMessages(context.Context, uuid.UUID, uuid.UUID, int64, int64, int) (readmodel.MessagePage, error)
	ListThread(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, int64, int) (readmodel.ThreadPage, error)
}

type AttachmentCleanupRepository interface {
	CreateMany(context.Context, []*attachmentcleanup.Job) error
}

type OutboxRepository interface {
	Create(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID, string, string, int64, []byte, time.Time) error
}

type TransactionManager interface {
	Do(context.Context, func(context.Context) error) error
}
