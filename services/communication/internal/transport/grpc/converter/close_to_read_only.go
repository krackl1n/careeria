package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
)

type CloseConversationToReadOnlyInput struct {
	ConversationID uuid.UUID
	Expected       int64
}

func ToCloseConversationToReadOnlyInput(req *pb.CloseConversationToReadOnlyRequest) (CloseConversationToReadOnlyInput, error) {
	var out CloseConversationToReadOnlyInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.ConversationID, err = requestUUID(req.GetConversationId(), "conversation_id")
	if err != nil {
		return out, err
	}

	out.Expected = req.GetExpectedConversationVersion()
	return out, nil
}

func FromCloseConversationToReadOnlyOutput(value *conversation.Conversation) (*pb.CloseConversationToReadOnlyResponse, error) {
	entity, err := Conversation(value)
	if err != nil {
		return nil, err
	}

	return &pb.CloseConversationToReadOnlyResponse{Conversation: entity}, nil
}
