package converter

import (
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/domain/role"
)

func MemberRoleToProto(value role.Role) (pb.MemberRole, error) {
	encoded, ok := pb.MemberRole_value["MEMBER_ROLE_"+string(value)]
	if !ok || encoded == 0 {
		return 0, status.Error(codes.Internal, "invalid company resource MemberRole")
	}

	return pb.MemberRole(encoded), nil
}

func MemberRoleFromProto(value pb.MemberRole) (role.Role, error) {
	name, ok := pb.MemberRole_name[int32(value)]
	if !ok || value == 0 {
		return "", status.Error(codes.InvalidArgument, "invalid MemberRole")
	}

	return role.Role(strings.TrimPrefix(name, "MEMBER_ROLE_")), nil
}
