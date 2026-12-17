package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/domain/readmodel"
)

type UnblockCompanyInput struct {
	CompanyID       uuid.UUID
	ExpectedCompany int64
	Reason          string
}

func ToUnblockCompanyInput(req *pb.UnblockCompanyRequest) (UnblockCompanyInput, error) {
	var out UnblockCompanyInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.CompanyID, err = requestUUID(req.CompanyId, "company_id")
	if err != nil {
		return out, err
	}
	out.ExpectedCompany = req.ExpectedVersion
	out.Reason = req.Reason
	return out, nil
}

func FromUnblockCompanyOutput(value readmodel.Company) (*pb.UnblockCompanyResponse, error) {
	entity, err := Company(value)
	if err != nil {
		return nil, err
	}

	return &pb.UnblockCompanyResponse{Company: entity}, nil
}
