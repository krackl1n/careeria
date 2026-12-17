package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
)

type AddParticipantInput struct {
	ConversationID uuid.UUID
	IdentityID     uuid.UUID
	Expected       int64
}

func ToAddParticipantInput(req *pb.AddParticipantRequest) (AddParticipantInput, error) {
	var out AddParticipantInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.ConversationID, err = requestUUID(req.GetConversationId(), "conversation_id")
	if err != nil {
		return out, err
	}

	out.IdentityID, err = requestUUID(req.GetParticipantIdentityId(), "participant_identity_id")
	if err != nil {
		return out, err
	}

	out.Expected = req.GetExpectedConversationVersion()
	return out, nil
}

func FromAddParticipantOutput(value *conversation.Conversation, identityID uuid.UUID) (*pb.AddParticipantResponse, error) {
	p, err := selectedParticipant(value, identityID)
	if err != nil {
		return nil, err
	}

	return &pb.AddParticipantResponse{Participant: p, ConversationVersion: value.Version}, nil
}
