package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/domain/verification"
)

type GetVerificationRequestInput struct {
	CompanyID uuid.UUID
	RequestID uuid.UUID
}

func ToGetVerificationRequestInput(req *pb.GetVerificationRequestRequest) (GetVerificationRequestInput, error) {
	var out GetVerificationRequestInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.CompanyID, err = requestUUID(req.CompanyId, "company_id")
	if err != nil {
		return out, err
	}
	out.RequestID, err = requestUUID(req.VerificationRequestId, "verification_request_id")
	if err != nil {
		return out, err
	}

	return out, nil
}

func FromGetVerificationRequestOutput(value *verification.Request, companyVersion int64) (*pb.GetVerificationRequestResponse, error) {
	entity, err := VerificationRequest(value)
	if err != nil {
		return nil, err
	}

	return &pb.GetVerificationRequestResponse{VerificationRequest: entity, CompanyVersion: companyVersion}, nil
}
