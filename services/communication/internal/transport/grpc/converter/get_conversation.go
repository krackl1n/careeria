package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readreceipt"
)

type GetConversationInput struct{ ConversationID uuid.UUID }

func ToGetConversationInput(req *pb.GetConversationRequest) (GetConversationInput, error) {
	var out GetConversationInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.ConversationID, err = requestUUID(req.GetConversationId(), "conversation_id")
	if err != nil {
		return out, err
	}

	return out, nil
}

func FromGetConversationOutput(value *conversation.Conversation, receipt *readreceipt.ReadReceipt, actorID uuid.UUID) (*pb.GetConversationResponse, error) {
	entity, err := Conversation(value)
	if err != nil {
		return nil, err
	}

	members, err := Participants(value)
	if err != nil {
		return nil, err
	}

	own, err := selectedParticipant(value, actorID)
	if err != nil {
		return nil, err
	}

	if receipt == nil || receipt.ConversationID != value.ID || receipt.IdentityID != actorID || receipt.LastReadSequence < 0 {
		return nil, status.Error(codes.Internal, "read receipt does not match conversation")
	}

	return &pb.GetConversationResponse{
		Conversation:        entity,
		Participants:        members,
		VisibleFromSequence: own.VisibleFromSequence,
		LastReadSequence:    responseSequence(receipt.LastReadSequence),
	}, nil
}
