package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	i "github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ListInterviewsByApplicationInput struct {
	ApplicationID uuid.UUID
}

func ToListInterviewsByApplicationInput(req *pb.ListInterviewsByApplicationRequest) (ListInterviewsByApplicationInput, error) {
	var out ListInterviewsByApplicationInput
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

func ToListInterviewsByApplicationResponse(value []*i.Interview) (*pb.ListInterviewsByApplicationResponse, error) {
	items := make([]*pb.Interview, 0, len(value))
	for _, entity := range value {
		item, err := Interview(entity)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return &pb.ListInterviewsByApplicationResponse{Interviews: items}, nil
}
