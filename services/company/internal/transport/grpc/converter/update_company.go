package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/domain/company"
	"github.com/krackl1n/careeria/services/company/internal/domain/readmodel"
)

type UpdateCompanyInput struct {
	CompanyID       uuid.UUID
	ExpectedCompany int64
	Profile         company.Profile
}

func ToUpdateCompanyInput(req *pb.UpdateCompanyRequest) (UpdateCompanyInput, error) {
	var out UpdateCompanyInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.CompanyID, err = requestUUID(req.CompanyId, "company_id")
	if err != nil {
		return out, err
	}
	out.ExpectedCompany = req.ExpectedVersion
	out.Profile, err = ProfileFromProto(req.Details)
	if err != nil {
		return out, err
	}

	return out, nil
}

func FromUpdateCompanyOutput(value readmodel.Company) (*pb.UpdateCompanyResponse, error) {
	entity, err := Company(value)
	if err != nil {
		return nil, err
	}

	return &pb.UpdateCompanyResponse{Company: entity}, nil
}
