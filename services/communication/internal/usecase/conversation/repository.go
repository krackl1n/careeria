package conversation

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
	"github.com/krackl1n/careeria/services/communication/internal/domain/directpair"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
)

type ConversationRepository interface {
	Create(context.Context, *conversation.Conversation, uuid.UUID, string) error
	GetByID(context.Context, uuid.UUID) (*conversation.Conversation, error)
	GetByPair(context.Context, directpair.Pair) (*conversation.Conversation, error)
	Lock(context.Context, uuid.UUID) (*conversation.Conversation, error)
	Update(context.Context, *conversation.Conversation, int64) error
}

type CreationRequestRepository interface {
	Create(context.Context, uuid.UUID, uuid.UUID, string, time.Time) error
	GetConversation(context.Context, uuid.UUID) (uuid.UUID, string, error)
}

type ConversationViewRepository interface {
	ListConversations(context.Context, uuid.UUID, bool, int, *readmodel.ConversationCursor) (readmodel.ConversationPage, error)
}

type OutboxRepository interface {
	Create(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID, string, string, int64, []byte, time.Time) error
}

type TransactionManager interface {
	Do(context.Context, func(context.Context) error) error
}
