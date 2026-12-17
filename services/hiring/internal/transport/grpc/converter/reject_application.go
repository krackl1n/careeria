package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	a "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type RejectApplicationInput struct {
	ApplicationID   uuid.UUID
	ExpectedVersion int64
	Code            a.RejectCode
	Comment         string
}

func ToRejectApplicationInput(req *pb.RejectApplicationRequest) (RejectApplicationInput, error) {
	var out RejectApplicationInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}
	var err error
	out.ApplicationID, err = UUID(req.ApplicationId, "application_id")
	if err != nil {
		return out, err
	}
	out.ExpectedVersion = req.ExpectedVersion
	out.Code, err = RejectCodeFromProto(req.Code)
	if err != nil {
		return out, err
	}
	out.Comment = req.Comment
	return out, nil
}
