package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readreceipt"
)

type MarkMessagesAsReadInput struct {
	ConversationID uuid.UUID
	MessageID      uuid.UUID
	Expected       int64
}

func ToMarkMessagesAsReadInput(req *pb.MarkMessagesAsReadRequest) (MarkMessagesAsReadInput, error) {
	var out MarkMessagesAsReadInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.ConversationID, err = requestUUID(req.GetConversationId(), "conversation_id")
	if err != nil {
		return out, err
	}

	out.MessageID, err = requestUUID(req.GetLastReadMessageId(), "last_read_message_id")
	if err != nil {
		return out, err
	}

	out.Expected = req.GetExpectedConversationVersion()
	return out, nil
}

func FromMarkMessagesAsReadOutput(value *readreceipt.ReadReceipt, version int64) (*pb.MarkMessagesAsReadResponse, error) {
	receipt, err := ReadReceipt(value)
	if err != nil {
		return nil, err
	}

	return &pb.MarkMessagesAsReadResponse{Receipt: receipt, ConversationVersion: version}, nil
}
