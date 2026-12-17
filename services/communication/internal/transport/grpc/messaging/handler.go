package messaging

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/domain/attachment"
	"github.com/krackl1n/careeria/services/communication/internal/domain/reaction"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readreceipt"
	"github.com/krackl1n/careeria/services/communication/internal/domain/sendoperation"
)

type Service interface {
	SendMessage(
		ctx context.Context,
		actorID, conversationID, operationID uuid.UUID,
		expected int64,
		content string,
		fileIDs []uuid.UUID,
		replyID uuid.UUID,
	) (*sendoperation.Operation, readmodel.Message, int64, error)
	GetSendOperation(ctx context.Context, actorID, conversationID, operationID uuid.UUID) (*sendoperation.Operation, readmodel.Message, int64, error)
	GetMessage(ctx context.Context, actorID, conversationID uuid.UUID, messageID uuid.UUID) (readmodel.Message, error)
	ListMessages(ctx context.Context, actorID, conversationID uuid.UUID, before, after int64, limit int) (readmodel.MessagePage, error)
	ListThreadMessages(ctx context.Context, actorID, conversationID uuid.UUID, rootID uuid.UUID, after int64, limit int) (readmodel.ThreadPage, error)
	EditMessage(
		ctx context.Context,
		actorID, conversationID, messageID uuid.UUID,
		expectedConversation, expectedMessage int64,
		content string,
	) (readmodel.Message, int64, error)
	DeleteMessage(
		ctx context.Context,
		actorID, conversationID, messageID uuid.UUID,
		expectedConversation, expectedMessage int64,
	) (readmodel.Message, int64, error)
	MarkMessagesAsRead(ctx context.Context, actorID, conversationID, messageID uuid.UUID, expected int64) (*readreceipt.ReadReceipt, int64, error)
	AddReaction(ctx context.Context, actorID, conversationID, messageID uuid.UUID, code string, expected int64) (*reaction.Reaction, int64, error)
	RemoveReaction(ctx context.Context, actorID, conversationID, messageID uuid.UUID, code string, expected int64) (bool, int64, error)
	GetAttachmentDownloadURL(ctx context.Context, actorID, conversationID, messageID, attachmentID uuid.UUID) (attachment.Download, error)
}

type Handler struct {
	pb.UnimplementedMessagingServiceServer
	service         Service
	defaultPageSize int
}

func NewHandler(service Service, defaultPageSize int) (*Handler, error) {
	if service == nil {
		return nil, fmt.Errorf("messaging service is required")
	}

	if defaultPageSize < 1 || defaultPageSize > 100 {
		return nil, fmt.Errorf("messaging default page size must be within 1..100")
	}

	return &Handler{service: service, defaultPageSize: defaultPageSize}, nil
}
