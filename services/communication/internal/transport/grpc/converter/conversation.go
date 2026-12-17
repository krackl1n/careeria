package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
)

func Conversation(value *conversation.Conversation) (*pb.Conversation, error) {
	if value == nil || value.ID == uuid.Nil || value.NextSequence < 1 || value.Version < 1 {
		return nil, status.Error(codes.Internal, "missing or invalid conversation")
	}

	kind, err := ConversationTypeToProto(value.Type)
	if err != nil {
		return nil, err
	}

	state, err := ConversationStatusToProto(value.Status)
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

	return &pb.Conversation{
		Id:                  value.ID.String(),
		Type:                kind,
		ContextId:           responseUUID(value.ContextID),
		Status:              state,
		LastMessageSequence: value.NextSequence - 1,
		Version:             value.Version,
		CreatedAt:           created,
		UpdatedAt:           updated,
	}, nil
}
