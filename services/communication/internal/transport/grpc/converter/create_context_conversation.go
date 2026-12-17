package converter

import (
	"fmt"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
)

type CreateContextConversationInput struct {
	OperationID  uuid.UUID
	Type         conversation.Type
	ContextID    uuid.UUID
	Participants []uuid.UUID
}

func ToCreateContextConversationInput(req *pb.CreateContextConversationRequest) (CreateContextConversationInput, error) {
	var out CreateContextConversationInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.OperationID, err = requestUUID(req.GetOperationId(), "operation_id")
	if err != nil {
		return out, err
	}

	out.Type, err = ConversationTypeFromProto(req.GetType())
	if err != nil {
		return out, err
	}

	out.ContextID, err = requestUUID(req.GetContextId(), "context_id")
	if err != nil {
		return out, err
	}

	out.Participants = make([]uuid.UUID, len(req.GetParticipantIdentityIds()))
	for i, value := range req.GetParticipantIdentityIds() {
		out.Participants[i], err = requestUUID(value, fmt.Sprintf("participant_identity_ids[%d]", i))
		if err != nil {
			return out, err
		}
	}

	return out, nil
}

func FromCreateContextConversationOutput(value *conversation.Conversation) (*pb.CreateContextConversationResponse, error) {
	entity, err := Conversation(value)
	if err != nil {
		return nil, err
	}

	members, err := Participants(value)
	if err != nil {
		return nil, err
	}

	return &pb.CreateContextConversationResponse{Conversation: entity, Participants: members}, nil
}
