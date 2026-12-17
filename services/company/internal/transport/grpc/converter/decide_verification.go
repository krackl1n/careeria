package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/domain/verification"
)

type DecideVerificationInput struct {
	CompanyID       uuid.UUID
	RequestID       uuid.UUID
	ExpectedCompany int64
	ExpectedRequest int64
	Decision        verification.Decision
	Reason          string
}

func ToDecideVerificationInput(req *pb.DecideVerificationRequest) (DecideVerificationInput, error) {
	var out DecideVerificationInput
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
	out.ExpectedCompany = req.ExpectedCompanyVersion
	out.ExpectedRequest = req.ExpectedVersion
	out.Decision, err = VerificationDecisionFromProto(req.Decision)
	if err != nil {
		return out, err
	}
	out.Reason = req.Reason
	return out, nil
}

func FromDecideVerificationOutput(value *verification.Request, companyVersion int64) (*pb.DecideVerificationResponse, error) {
	entity, err := VerificationRequest(value)
	if err != nil {
		return nil, err
	}

	return &pb.DecideVerificationResponse{VerificationRequest: entity, CompanyVersion: companyVersion}, nil
}
