package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/domain/reaction"
)

func Reaction(value *reaction.Reaction) (*pb.MessageReaction, error) {
	if value == nil || value.MessageID == uuid.Nil || value.IdentityID == uuid.Nil {
		return nil, status.Error(codes.Internal, "missing or invalid message reaction")
	}

	created, err := responseTime(value.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &pb.MessageReaction{
		MessageId:  value.MessageID.String(),
		IdentityId: value.IdentityID.String(),
		EmojiCode:  value.Code,
		CreatedAt:  created,
	}, nil
}
