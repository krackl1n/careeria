package conversation

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readreceipt"
)

type Service interface {
	CreateDirectConversation(ctx context.Context, actorID, requestID, peerID uuid.UUID) (*conversation.Conversation, error)
	CreateContextConversation(ctx context.Context, actorID, requestID, contextID uuid.UUID, kind conversation.Type, members []uuid.UUID) (*conversation.Conversation, error)
	GetConversation(ctx context.Context, actorID, conversationID uuid.UUID) (*conversation.Conversation, *readreceipt.ReadReceipt, error)
	ListMyConversations(
		ctx context.Context,
		actorID uuid.UUID,
		includeArchived bool,
		limit int,
		cursor *readmodel.ConversationCursor,
	) (readmodel.ConversationPage, error)
	AddParticipant(ctx context.Context, actorID, conversationID uuid.UUID, identityID uuid.UUID, expected int64) (*conversation.Conversation, error)
	RemoveParticipant(ctx context.Context, actorID, conversationID uuid.UUID, identityID uuid.UUID, expected int64) (*conversation.Conversation, error)
	ArchiveConversationForMe(ctx context.Context, actorID, conversationID uuid.UUID, expected int64) (*conversation.Conversation, error)
	UnarchiveConversationForMe(ctx context.Context, actorID, conversationID uuid.UUID, expected int64) (*conversation.Conversation, error)
	CloseConversationToReadOnly(ctx context.Context, actorID, conversationID uuid.UUID, expected int64) (*conversation.Conversation, error)
}

type NameDirectory interface {
	DisplayNames(context.Context, []string) (map[string]string, error)
}
type TopicStore interface {
	SaveTopic(context.Context, uuid.UUID, string) error
	Topic(context.Context, uuid.UUID) (string, error)
}
type Handler struct {
	Topics TopicStore
	pb.UnimplementedConversationServiceServer
	Names           NameDirectory
	service         Service
	defaultPageSize int
}

func NewHandler(service Service, defaultPageSize int) (*Handler, error) {
	if service == nil {
		return nil, fmt.Errorf("conversation service is required")
	}

	if defaultPageSize < 1 || defaultPageSize > 100 {
		return nil, fmt.Errorf("conversation default page size must be within 1..100")
	}

	return &Handler{service: service, defaultPageSize: defaultPageSize}, nil
}
