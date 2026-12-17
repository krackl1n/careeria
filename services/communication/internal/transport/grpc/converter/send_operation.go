package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/communication/internal/domain/sendoperation"
)

func SendOperation(value *sendoperation.Operation) (*pb.MessageSendOperation, error) {
	if value == nil || value.ID == uuid.Nil || value.ConversationID == uuid.Nil || value.MessageID == uuid.Nil || value.Version < 1 || value.MessageSequence < 0 {
		return nil, status.Error(codes.Internal, "missing or invalid send operation")
	}

	state, err := MessageSendStatusToProto(value.Status)
	if err != nil {
		return nil, err
	}

	created, err := responseTime(value.CreatedAt)
	if err != nil {
		return nil, err
	}

	updated, err := responseTime(value.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return &pb.MessageSendOperation{
		Id:                       value.ID.String(),
		ConversationId:           value.ConversationID.String(),
		MessageId:                value.MessageID.String(),
		Status:                   state,
		FailureCode:              value.FailureCode,
		AttachmentCleanupPending: value.CleanupPending(),
		MessageSequence:          responseSequence(value.MessageSequence),
		Version:                  value.Version,
		CreatedAt:                created,
		UpdatedAt:                updated,
	}, nil
}

func sendResultMessage(op *sendoperation.Operation, value readmodel.Message) (*pb.ConversationMessageView, error) {
	if op == nil {
		return nil, status.Error(codes.Internal, "missing send operation")
	}

	if op.Status != sendoperation.Sent {
		if value.Message != nil {
			return nil, status.Error(codes.Internal, "uncommitted send returned a visible message")
		}

		return nil, nil
	}

	if value.Message == nil || value.Message.ID != op.MessageID || value.Message.ConversationID != op.ConversationID || value.Message.Sequence != op.MessageSequence {
		return nil, status.Error(codes.Internal, "send operation result differs from message")
	}

	return MessageView(value)
}
