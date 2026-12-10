package converter

import (
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/domain/verification"
)

func VerificationDecisionToProto(value verification.Decision) (pb.VerificationDecision, error) {
	encoded, ok := pb.VerificationDecision_value["VERIFICATION_DECISION_"+string(value)]
	if !ok || encoded == 0 {
		return 0, status.Error(codes.Internal, "invalid company resource VerificationDecision")
	}

	return pb.VerificationDecision(encoded), nil
}

func VerificationDecisionFromProto(value pb.VerificationDecision) (verification.Decision, error) {
	name, ok := pb.VerificationDecision_name[int32(value)]
	if !ok || value == 0 {
		return "", status.Error(codes.InvalidArgument, "invalid VerificationDecision")
	}

	return verification.Decision(strings.TrimPrefix(name, "VERIFICATION_DECISION_")), nil
}
