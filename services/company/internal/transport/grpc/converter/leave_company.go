package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/domain/member"
)

type LeaveCompanyInput struct {
	CompanyID       uuid.UUID
	ExpectedCompany int64
	ExpectedMember  int64
	Reason          string
}

func ToLeaveCompanyInput(req *pb.LeaveCompanyRequest) (LeaveCompanyInput, error) {
	var out LeaveCompanyInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.CompanyID, err = requestUUID(req.CompanyId, "company_id")
	if err != nil {
		return out, err
	}
	out.ExpectedCompany = req.ExpectedCompanyVersion
	out.ExpectedMember = req.ExpectedMemberVersion
	out.Reason = req.Reason
	return out, nil
}

func FromLeaveCompanyOutput(value *member.Member, companyVersion int64) (*pb.LeaveCompanyResponse, error) {
	entity, err := Member(value)
	if err != nil {
		return nil, err
	}

	return &pb.LeaveCompanyResponse{Member: entity, CompanyVersion: companyVersion}, nil
}
