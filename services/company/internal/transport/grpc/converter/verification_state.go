package converter

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/domain/verification"
)

func VerificationStateToProto(value verification.State) (pb.VerificationState, error) {
	encoded, ok := pb.VerificationState_value["VERIFICATION_STATE_"+string(value)]
	if !ok || encoded == 0 {
		return 0, status.Error(codes.Internal, "invalid company resource VerificationState")
	}

	return pb.VerificationState(encoded), nil
}
