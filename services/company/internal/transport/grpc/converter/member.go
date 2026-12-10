package converter

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/domain/member"
)

func Member(value *member.Member) (*pb.Member, error) {
	if value == nil {
		return nil, status.Error(codes.Internal, "missing member resource")
	}
	assignedRole, err := MemberRoleToProto(value.Role)
	if err != nil {
		return nil, err
	}
	state, err := MemberStatusToProto(value.Status)
	if err != nil {
		return nil, err
	}
	created, err := responseTime(value.CreatedAt)
	if err != nil {
		return nil, err
	}
	updated, err := responseTime(value.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return &pb.Member{
		Id:         value.ID.String(),
		CompanyId:  value.CompanyID.String(),
		IdentityId: value.IdentityID.String(),
		Role:       assignedRole,
		Status:     state,
		Version:    value.Version,
		CreatedAt:  created,
		UpdatedAt:  updated,
	}, nil
}
