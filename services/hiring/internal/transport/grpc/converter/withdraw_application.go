package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type WithdrawApplicationInput struct {
	ApplicationID   uuid.UUID
	ExpectedVersion int64
	Reason          string
}

func ToWithdrawApplicationInput(req *pb.WithdrawApplicationRequest) (WithdrawApplicationInput, error) {
	var out WithdrawApplicationInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}
	var err error
	out.ApplicationID, err = UUID(req.ApplicationId, "application_id")
	if err != nil {
		return out, err
	}
	out.ExpectedVersion = req.ExpectedVersion
	out.Reason = req.Reason
	return out, nil
}
