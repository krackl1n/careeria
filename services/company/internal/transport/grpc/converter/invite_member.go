package converter

import (
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/domain/invitation"
	"github.com/krackl1n/careeria/services/company/internal/domain/role"
)

type InviteMemberInput struct {
	CompanyID       uuid.UUID
	RequestID       uuid.UUID
	InviteeID       uuid.UUID
	ExpectedCompany int64
	ProposedRole    role.Role
	ExpiresAt       time.Time
}

func ToInviteMemberInput(req *pb.InviteMemberRequest) (InviteMemberInput, error) {
	var out InviteMemberInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.CompanyID, err = requestUUID(req.CompanyId, "company_id")
	if err != nil {
		return out, err
	}
	out.RequestID, err = requestUUID(req.CreateRequestId, "create_request_id")
	if err != nil {
		return out, err
	}
	out.InviteeID, err = requestUUID(req.InviteeIdentityId, "invitee_identity_id")
	if err != nil {
		return out, err
	}
	out.ExpectedCompany = req.ExpectedCompanyVersion
	out.ProposedRole, err = MemberRoleFromProto(req.ProposedRole)
	if err != nil {
		return out, err
	}
	out.ExpiresAt, err = requestTime(req.ExpiresAt, "expires_at")
	if err != nil {
		return out, err
	}

	return out, nil
}

func FromInviteMemberOutput(value *invitation.Invitation, companyVersion int64) (*pb.InviteMemberResponse, error) {
	entity, err := Invitation(value)
	if err != nil {
		return nil, err
	}

	return &pb.InviteMemberResponse{Invitation: entity, CompanyVersion: companyVersion}, nil
}
