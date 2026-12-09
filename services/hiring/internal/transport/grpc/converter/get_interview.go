package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	i "github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GetInterviewInput struct {
	InterviewID uuid.UUID
}

func ToGetInterviewInput(req *pb.GetInterviewRequest) (GetInterviewInput, error) {
	var out GetInterviewInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}
	var err error
	out.InterviewID, err = UUID(req.InterviewId, "interview_id")
	if err != nil {
		return out, err
	}
	return out, nil
}

func ToGetInterviewResponse(value *i.Interview) (*pb.GetInterviewResponse, error) {
	entity, err := Interview(value)
	if err != nil {
		return nil, err
	}
	return &pb.GetInterviewResponse{Interview: entity}, nil
}
