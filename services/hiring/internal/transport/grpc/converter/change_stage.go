package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	a "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ChangeStageInput struct {
	ApplicationID   uuid.UUID
	ExpectedVersion int64
	Stage           a.PipelineStage
	Reason          string
}

func ToChangeStageInput(req *pb.ChangeStageRequest) (ChangeStageInput, error) {
	var out ChangeStageInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}
	var err error
	out.ApplicationID, err = UUID(req.ApplicationId, "application_id")
	if err != nil {
		return out, err
	}
	out.ExpectedVersion = req.ExpectedVersion
	out.Stage, err = PipelineStageFromProto(req.Stage)
	if err != nil {
		return out, err
	}
	out.Reason = req.Reason
	return out, nil
}
