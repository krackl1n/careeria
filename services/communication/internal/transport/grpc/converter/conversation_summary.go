package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
)

func ConversationSummary(value readmodel.ConversationSummary) (*pb.ConversationSummary, error) {
	if value.ID == uuid.Nil || value.Version < 1 || value.VisibleFromSequence < 1 || value.LastMessageSequence < 0 || value.LastReadSequence < 0 {
		return nil, status.Error(codes.Internal, "invalid conversation summary")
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

	archived, err := optionalTime(value.ArchivedAt)
	if err != nil {
		return nil, err
	}

	return &pb.ConversationSummary{
		Conversation: &pb.Conversation{
			Id:                  value.ID.String(),
			Type:                kind,
			ContextId:           responseUUID(value.ContextID),
			Status:              state,
			Version:             value.Version,
			LastMessageSequence: value.LastMessageSequence,
			CreatedAt:           created,
			UpdatedAt:           updated,
		},
		VisibleFromSequence: value.VisibleFromSequence,
		LastReadSequence:    responseSequence(value.LastReadSequence),
		ArchivedAt:          archived,
	}, nil
}
