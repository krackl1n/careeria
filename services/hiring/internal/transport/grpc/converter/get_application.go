package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	a "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GetApplicationInput struct {
	ApplicationID uuid.UUID
}

func ToGetApplicationInput(req *pb.GetApplicationRequest) (GetApplicationInput, error) {
	var out GetApplicationInput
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

func ToGetApplicationResponse(value *a.JobApplication) (*pb.GetApplicationResponse, error) {
	entity, err := Application(value)
	if err != nil {
		return nil, err
	}
	return &pb.GetApplicationResponse{Application: entity}, nil
}
