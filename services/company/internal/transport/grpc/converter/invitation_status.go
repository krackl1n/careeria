package converter

import (
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/domain/invitation"
)

func InvitationStatusToProto(value invitation.Status) (pb.InvitationStatus, error) {
	encoded, ok := pb.InvitationStatus_value["INVITATION_STATUS_"+string(value)]
	if !ok || encoded == 0 {
		return 0, status.Error(codes.Internal, "invalid company resource InvitationStatus")
	}

	return pb.InvitationStatus(encoded), nil
}

func InvitationStatusFromProto(value pb.InvitationStatus) (invitation.Status, error) {
	name, ok := pb.InvitationStatus_name[int32(value)]
	if !ok || value == 0 {
		return "", status.Error(codes.InvalidArgument, "invalid InvitationStatus")
	}

	return invitation.Status(strings.TrimPrefix(name, "INVITATION_STATUS_")), nil
}
