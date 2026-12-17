package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/domain/verification"
)

type SubmitVerificationInput struct {
	CompanyID       uuid.UUID
	RequestID       uuid.UUID
	ExpectedCompany int64
}

func ToSubmitVerificationInput(req *pb.SubmitVerificationRequest) (SubmitVerificationInput, error) {
	var out SubmitVerificationInput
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
	out.ExpectedCompany = req.ExpectedCompanyVersion
	return out, nil
}

func FromSubmitVerificationOutput(value *verification.Request, companyVersion int64) (*pb.SubmitVerificationResponse, error) {
	entity, err := VerificationRequest(value)
	if err != nil {
		return nil, err
	}

	return &pb.SubmitVerificationResponse{VerificationRequest: entity, CompanyVersion: companyVersion}, nil
}
