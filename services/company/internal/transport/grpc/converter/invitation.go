package converter

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/domain/invitation"
)

func Invitation(value *invitation.Invitation) (*pb.Invitation, error) {
	if value == nil {
		return nil, status.Error(codes.Internal, "missing invitation resource")
	}
	proposedRole, err := MemberRoleToProto(value.ProposedRole)
	if err != nil {
		return nil, err
	}
	state, err := InvitationStatusToProto(value.Status)
	if err != nil {
		return nil, err
	}
	expires, err := responseTime(value.ExpiresAt)
	if err != nil {
		return nil, err
	}
	accepted, err := optionalTime(value.AcceptedAt)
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

	return &pb.Invitation{
		Id:                value.ID.String(),
		CompanyId:         value.CompanyID.String(),
		InviteeIdentityId: value.InviteeIdentityID.String(),
		ProposedRole:      proposedRole,
		Status:            state,
		InvitedBy:         value.InvitedBy.String(),
		ExpiresAt:         expires,
		AcceptedAt:        accepted,
		Version:           value.Version,
		CreatedAt:         created,
		UpdatedAt:         updated,
	}, nil
}
