package converter

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	"github.com/krackl1n/careeria/services/communication/internal/domain/participant"
)

func ConversationRoleToProto(value participant.Role) (pb.ConversationRole, error) {
	switch value {
	case participant.Owner:
		return pb.ConversationRole_CONVERSATION_ROLE_OWNER, nil
	case participant.Member:
		return pb.ConversationRole_CONVERSATION_ROLE_MEMBER, nil
	default:
		return 0, status.Error(codes.Internal, "unknown domain participant role")
	}
}
