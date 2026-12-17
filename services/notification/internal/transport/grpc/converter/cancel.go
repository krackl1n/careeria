package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/notification/v1"
)

func ToCancel(req *pb.CancelNotificationRequest) (uuid.UUID, int64, error) {
	if req == nil {
		return uuid.Nil, 0, status.Error(codes.InvalidArgument, "cancellation request is required")
	}
	value, err := id(req.JobId)
	return value, req.ExpectedVersion, err
}
