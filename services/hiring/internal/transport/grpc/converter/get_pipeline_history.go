package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	"github.com/krackl1n/careeria/services/hiring/internal/domain/readmodel"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GetPipelineHistoryInput struct {
	ApplicationID uuid.UUID
}

func ToGetPipelineHistoryInput(req *pb.GetPipelineHistoryRequest) (GetPipelineHistoryInput, error) {
	var out GetPipelineHistoryInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}
	var err error
	out.ApplicationID, err = UUID(req.ApplicationId, "application_id")
	if err != nil {
		return out, err
	}
	return out, nil
}

func ToGetPipelineHistoryResponse(value *readmodel.PipelineHistory) (*pb.GetPipelineHistoryResponse, error) {
	if value == nil {
		return nil, status.Error(codes.Internal, "missing pipeline history")
	}
	app, err := Application(value.Application)
	if err != nil {
		return nil, err
	}
	transitions := make([]*pb.StageTransition, 0, len(value.Transitions))
	for _, item := range value.Transitions {
		transition, err := StageTransition(item)
		if err != nil {
			return nil, err
		}
		transitions = append(transitions, transition)
	}
	return &pb.GetPipelineHistoryResponse{Application: app, Transitions: transitions}, nil
}
