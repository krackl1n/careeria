package converter

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/domain/message"
)

func ConversationMessageStatusToProto(value message.Status) (pb.ConversationMessageStatus, error) {
	switch value {
	case message.Sent:
		return pb.ConversationMessageStatus_CONVERSATION_MESSAGE_STATUS_SENT, nil
	case message.Edited:
		return pb.ConversationMessageStatus_CONVERSATION_MESSAGE_STATUS_EDITED, nil
	case message.SoftDeleted:
		return pb.ConversationMessageStatus_CONVERSATION_MESSAGE_STATUS_SOFT_DELETED, nil
	default:
		return 0, status.Error(codes.Internal, "unknown domain message status")
	}
}
