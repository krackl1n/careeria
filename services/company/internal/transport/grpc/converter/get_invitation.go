package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/domain/invitation"
)

type GetInvitationInput struct {
	CompanyID    uuid.UUID
	InvitationID uuid.UUID
}

func ToGetInvitationInput(req *pb.GetInvitationRequest) (GetInvitationInput, error) {
	var out GetInvitationInput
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

	return out, nil
}

func FromGetInvitationOutput(value *invitation.Invitation, companyVersion int64) (*pb.GetInvitationResponse, error) {
	entity, err := Invitation(value)
	if err != nil {
		return nil, err
	}

	return &pb.GetInvitationResponse{Invitation: entity, CompanyVersion: companyVersion}, nil
}
