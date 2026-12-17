package converter

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
)

func ConversationStatusToProto(value conversation.Status) (pb.ConversationStatus, error) {
	switch value {
	case conversation.Active:
		return pb.ConversationStatus_CONVERSATION_STATUS_ACTIVE, nil
	case conversation.ReadOnly:
		return pb.ConversationStatus_CONVERSATION_STATUS_READ_ONLY, nil
	case conversation.Archived:
		return pb.ConversationStatus_CONVERSATION_STATUS_ARCHIVED, nil
	default:
		return 0, status.Error(codes.Internal, "unknown domain conversation status")
	}
}
