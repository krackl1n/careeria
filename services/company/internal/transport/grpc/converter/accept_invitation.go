package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/domain/invitation"
	"github.com/krackl1n/careeria/services/company/internal/domain/member"
)

type AcceptInvitationInput struct {
	CompanyID          uuid.UUID
	InvitationID       uuid.UUID
	ExpectedCompany    int64
	ExpectedInvitation int64
}

func ToAcceptInvitationInput(req *pb.AcceptInvitationRequest) (AcceptInvitationInput, error) {
	var out AcceptInvitationInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.CompanyID, err = requestUUID(req.CompanyId, "company_id")
	if err != nil {
		return out, err
	}
	out.InvitationID, err = requestUUID(req.InvitationId, "invitation_id")
	if err != nil {
		return out, err
	}
	out.ExpectedCompany = req.ExpectedCompanyVersion
	out.ExpectedInvitation = req.ExpectedVersion
	return out, nil
}

func FromAcceptInvitationOutput(value *invitation.Invitation, owner *member.Member, companyVersion int64) (*pb.AcceptInvitationResponse, error) {
	entity, err := Invitation(value)
	if err != nil {
		return nil, err
	}
	member, err := Member(owner)
	if err != nil {
		return nil, err
	}

	return &pb.AcceptInvitationResponse{Invitation: entity, CompanyVersion: companyVersion, Member: member}, nil
}
