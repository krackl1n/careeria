package converter

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/domain/participant"
)

func ConversationMembershipStatusToProto(value participant.Status) (pb.ConversationMembershipStatus, error) {
	switch value {
	case participant.Active:
		return pb.ConversationMembershipStatus_CONVERSATION_MEMBERSHIP_STATUS_ACTIVE, nil
	case participant.Removed:
		return pb.ConversationMembershipStatus_CONVERSATION_MEMBERSHIP_STATUS_REMOVED, nil
	default:
		return 0, status.Error(codes.Internal, "unknown domain participant status")
	}
}
