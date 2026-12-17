package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readreceipt"
)

func ReadReceipt(value *readreceipt.ReadReceipt) (*pb.ConversationReadReceipt, error) {
	if value == nil || value.ConversationID == uuid.Nil || value.IdentityID == uuid.Nil || value.LastReadSequence < 0 {
		return nil, status.Error(codes.Internal, "missing or invalid read receipt")
	}

	updated, err := responseTime(value.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return &pb.ConversationReadReceipt{
		ConversationId:   value.ConversationID.String(),
		IdentityId:       value.IdentityID.String(),
		LastReadSequence: responseSequence(value.LastReadSequence),
		UpdatedAt:        updated,
	}, nil
}
