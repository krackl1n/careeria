package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/domain/invitation"
	"github.com/krackl1n/careeria/services/company/internal/domain/readmodel"
)

type ListInvitationsInput struct {
	CompanyID uuid.UUID
	Statuses  []invitation.Status
	Limit     int
	Cursor    *readmodel.Cursor
}

func ToListInvitationsInput(req *pb.ListInvitationsRequest) (ListInvitationsInput, error) {
	var out ListInvitationsInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.CompanyID, err = requestUUID(req.CompanyId, "company_id")
	if err != nil {
		return out, err
	}
	out.Statuses = make([]invitation.Status, len(req.Statuses))
	for i, value := range req.Statuses {
		out.Statuses[i], err = InvitationStatusFromProto(value)
		if err != nil {
			return out, err
		}
	}
	out.Limit = int(req.PageSize)
	out.Cursor, err = decodeCursor(req.PageToken, newPageScope(out.CompanyID, "invitations", out.Statuses))
	if err != nil {
		return out, err
	}

	return out, nil
}

func FromListInvitationsOutput(
	value readmodel.InvitationPage,
	companyVersion int64,
	companyID uuid.UUID,
	statuses []invitation.Status,
) (*pb.ListInvitationsResponse, error) {
	items := make([]*pb.Invitation, 0, len(value.Invitations))
	for _, item := range value.Invitations {
		encoded, err := Invitation(item)
		if err != nil {
			return nil, err
		}
		items = append(items, encoded)
	}
	token, err := encodeCursor(value.Next, newPageScope(companyID, "invitations", statuses))
	if err != nil {
		return nil, err
	}

	return &pb.ListInvitationsResponse{Invitations: items, NextPageToken: token, CompanyVersion: companyVersion}, nil
}
