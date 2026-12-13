package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
)

type GetMessageInput struct {
	ConversationID uuid.UUID
	MessageID      uuid.UUID
}

func ToGetMessageInput(req *pb.GetMessageRequest) (GetMessageInput, error) {
	var out GetMessageInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.ConversationID, err = requestUUID(req.GetConversationId(), "conversation_id")
	if err != nil {
		return out, err
	}

	out.MessageID, err = requestUUID(req.GetMessageId(), "message_id")
	if err != nil {
		return out, err
	}

	return out, nil
}

func FromGetMessageOutput(value readmodel.Message) (*pb.GetMessageResponse, error) {
	item, err := MessageView(value)
	if err != nil {
		return nil, err
	}

	return &pb.GetMessageResponse{Message: item}, nil
}
