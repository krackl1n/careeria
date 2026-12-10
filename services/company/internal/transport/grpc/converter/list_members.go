package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/domain/member"
	"github.com/krackl1n/careeria/services/company/internal/domain/readmodel"
)

type ListMembersInput struct {
	CompanyID uuid.UUID
	Statuses  []member.Status
	Limit     int
	Cursor    *readmodel.Cursor
}

func ToListMembersInput(req *pb.ListMembersRequest) (ListMembersInput, error) {
	var out ListMembersInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.CompanyID, err = requestUUID(req.CompanyId, "company_id")
	if err != nil {
		return out, err
	}
	out.Statuses = make([]member.Status, len(req.Statuses))
	for i, value := range req.Statuses {
		out.Statuses[i], err = MemberStatusFromProto(value)
		if err != nil {
			return out, err
		}
	}
	out.Limit = int(req.PageSize)
	out.Cursor, err = decodeCursor(req.PageToken, newPageScope(out.CompanyID, "members", out.Statuses))
	if err != nil {
		return out, err
	}

	return out, nil
}

func FromListMembersOutput(value readmodel.MemberPage, companyVersion int64, companyID uuid.UUID, statuses []member.Status) (*pb.ListMembersResponse, error) {
	items := make([]*pb.Member, 0, len(value.Members))
	for _, item := range value.Members {
		encoded, err := Member(item)
		if err != nil {
			return nil, err
		}
		items = append(items, encoded)
	}
	token, err := encodeCursor(value.Next, newPageScope(companyID, "members", statuses))
	if err != nil {
		return nil, err
	}

	return &pb.ListMembersResponse{Members: items, NextPageToken: token, CompanyVersion: companyVersion}, nil
}
