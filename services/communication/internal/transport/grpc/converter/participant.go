package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
	"github.com/krackl1n/careeria/services/communication/internal/domain/participant"
)

func Participant(value participant.Participant) (*pb.ConversationParticipant, error) {
	if value.ConversationID == uuid.Nil || value.IdentityID == uuid.Nil || value.VisibleFromSequence < 1 {
		return nil, status.Error(codes.Internal, "invalid conversation participant")
	}

	role, err := ConversationRoleToProto(value.Role)
	if err != nil {
		return nil, err
	}

	state, err := ConversationMembershipStatusToProto(value.Status)
	if err != nil {
		return nil, err
	}

	joined, err := responseTime(value.JoinedAt)
	if err != nil {
		return nil, err
	}

	removed, err := optionalTime(value.RemovedAt)
	if err != nil {
		return nil, err
	}

	archived, err := optionalTime(value.ArchivedAt)
	if err != nil {
		return nil, err
	}

	return &pb.ConversationParticipant{
		ConversationId:      value.ConversationID.String(),
		IdentityId:          value.IdentityID.String(),
		Role:                role,
		Status:              state,
		VisibleFromSequence: value.VisibleFromSequence,
		JoinedAt:            joined,
		RemovedAt:           removed,
		ArchivedAt:          archived,
		IsMuted:             value.IsMuted,
	}, nil
}

func Participants(value *conversation.Conversation) ([]*pb.ConversationParticipant, error) {
	if value == nil {
		return nil, status.Error(codes.Internal, "missing conversation")
	}

	items := make([]*pb.ConversationParticipant, 0, len(value.Participants))
	for _, p := range value.Participants {
		if p.ConversationID != value.ID {
			return nil, status.Error(codes.Internal, "participant belongs to another conversation")
		}

		item, err := Participant(p)
		if err != nil {
			return nil, err
		}

		items = append(items, item)
	}

	return items, nil
}

func selectedParticipant(value *conversation.Conversation, id uuid.UUID) (*pb.ConversationParticipant, error) {
	if value == nil {
		return nil, status.Error(codes.Internal, "missing conversation")
	}

	for _, p := range value.Participants {
		if p.IdentityID == id {
			if p.ConversationID != value.ID {
				return nil, status.Error(codes.Internal, "participant belongs to another conversation")
			}

			return Participant(p)
		}
	}

	return nil, status.Error(codes.Internal, "service returned no requested participant")
}
