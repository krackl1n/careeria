package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/domain/invitation"
)

type RevokeInvitationInput struct {
	CompanyID          uuid.UUID
	InvitationID       uuid.UUID
	ExpectedCompany    int64
	ExpectedInvitation int64
}

func ToRevokeInvitationInput(req *pb.RevokeInvitationRequest) (RevokeInvitationInput, error) {
	var out RevokeInvitationInput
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

func FromRevokeInvitationOutput(value *invitation.Invitation, companyVersion int64) (*pb.RevokeInvitationResponse, error) {
	entity, err := Invitation(value)
	if err != nil {
		return nil, err
	}

	return &pb.RevokeInvitationResponse{Invitation: entity, CompanyVersion: companyVersion}, nil
}
