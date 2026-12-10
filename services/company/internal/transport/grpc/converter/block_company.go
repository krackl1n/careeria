package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/domain/readmodel"
)

type BlockCompanyInput struct {
	CompanyID       uuid.UUID
	ExpectedCompany int64
	Reason          string
}

func ToBlockCompanyInput(req *pb.BlockCompanyRequest) (BlockCompanyInput, error) {
	var out BlockCompanyInput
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

func FromBlockCompanyOutput(value readmodel.Company) (*pb.BlockCompanyResponse, error) {
	entity, err := Company(value)
	if err != nil {
		return nil, err
	}

	return &pb.BlockCompanyResponse{Company: entity}, nil
}
