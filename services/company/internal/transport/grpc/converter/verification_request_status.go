package converter

import (
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	"github.com/krackl1n/careeria/services/company/internal/domain/verification"
)

func VerificationRequestStatusToProto(value verification.Status) (pb.VerificationRequestStatus, error) {
	encoded, ok := pb.VerificationRequestStatus_value["VERIFICATION_REQUEST_STATUS_"+string(value)]
	if !ok || encoded == 0 {
		return 0, status.Error(codes.Internal, "invalid company resource VerificationRequestStatus")
	}

	return pb.VerificationRequestStatus(encoded), nil
}

func VerificationRequestStatusFromProto(value pb.VerificationRequestStatus) (verification.Status, error) {
	name, ok := pb.VerificationRequestStatus_name[int32(value)]
	if !ok || value == 0 {
		return "", status.Error(codes.InvalidArgument, "invalid VerificationRequestStatus")
	}

	return verification.Status(strings.TrimPrefix(name, "VERIFICATION_REQUEST_STATUS_")), nil
}
