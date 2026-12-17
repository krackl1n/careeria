package converter

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
)

func ConversationTypeToProto(value conversation.Type) (pb.ConversationType, error) {
	switch value {
	case conversation.Direct:
		return pb.ConversationType_CONVERSATION_TYPE_DIRECT, nil
	case conversation.Application:
		return pb.ConversationType_CONVERSATION_TYPE_APPLICATION, nil
	case conversation.Interview:
		return pb.ConversationType_CONVERSATION_TYPE_INTERVIEW, nil
	default:
		return 0, status.Error(codes.Internal, "unknown domain conversation type")
	}
}

func ConversationTypeFromProto(value pb.ConversationType) (conversation.Type, error) {
	switch value {
	case pb.ConversationType_CONVERSATION_TYPE_DIRECT:
		return conversation.Direct, nil
	case pb.ConversationType_CONVERSATION_TYPE_APPLICATION:
		return conversation.Application, nil
	case pb.ConversationType_CONVERSATION_TYPE_INTERVIEW:
		return conversation.Interview, nil
	default:
		return "", status.Error(codes.InvalidArgument, "unknown conversation type")
	}
}
