package converter

import (
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/domain/member"
)

func MemberStatusToProto(value member.Status) (pb.MemberStatus, error) {
	encoded, ok := pb.MemberStatus_value["MEMBER_STATUS_"+string(value)]
	if !ok || encoded == 0 {
		return 0, status.Error(codes.Internal, "invalid company resource MemberStatus")
	}

	return pb.MemberStatus(encoded), nil
}

func MemberStatusFromProto(value pb.MemberStatus) (member.Status, error) {
	name, ok := pb.MemberStatus_name[int32(value)]
	if !ok || value == 0 {
		return "", status.Error(codes.InvalidArgument, "invalid MemberStatus")
	}

	return member.Status(strings.TrimPrefix(name, "MEMBER_STATUS_")), nil
}
