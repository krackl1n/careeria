package converter

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/domain/verification"
)

func VerificationRequest(value *verification.Request) (*pb.VerificationRequest, error) {
	if value == nil {
		return nil, status.Error(codes.Internal, "missing verification resource")
	}
	state, err := VerificationRequestStatusToProto(value.Status)
	if err != nil {
		return nil, err
	}
	submitted, err := responseTime(value.SubmittedAt)
	if err != nil {
		return nil, err
	}
	decided, err := optionalTime(value.DecidedAt)
	if err != nil {
		return nil, err
	}

	return &pb.VerificationRequest{
		Id:          value.ID.String(),
		CompanyId:   value.CompanyID.String(),
		SubmittedBy: value.SubmittedBy.String(),
		Ordinal:     value.Ordinal,
		Status:      state,
		SubmittedRegistration: &pb.RegistrationDetails{
			LegalName: value.SubmittedRegistration.LegalName,
			Country:   value.SubmittedRegistration.Country,
			Number:    value.SubmittedRegistration.Number,
		},
		SubmittedAt:    submitted,
		DecidedBy:      optionalUUID(value.DecidedBy),
		DecidedAt:      decided,
		DecisionReason: value.DecisionReason,
		Version:        value.Version,
	}, nil
}
