package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
)

type CreateDirectConversationInput struct {
	OperationID uuid.UUID
	PeerID      uuid.UUID
}

func ToCreateDirectConversationInput(req *pb.CreateDirectConversationRequest) (CreateDirectConversationInput, error) {
	var out CreateDirectConversationInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.OperationID, err = requestUUID(req.GetOperationId(), "operation_id")
	if err != nil {
		return out, err
	}

	out.PeerID, err = requestUUID(req.GetPeerIdentityId(), "peer_identity_id")
	if err != nil {
		return out, err
	}

	return out, nil
}

func FromCreateDirectConversationOutput(value *conversation.Conversation) (*pb.CreateDirectConversationResponse, error) {
	entity, err := Conversation(value)
	if err != nil {
		return nil, err
	}

	members, err := Participants(value)
	if err != nil {
		return nil, err
	}

	return &pb.CreateDirectConversationResponse{Conversation: entity, Participants: members}, nil
}
