package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	i "github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GetMeetingAccessInput struct {
	InterviewID uuid.UUID
}

func ToGetMeetingAccessInput(req *pb.GetMeetingAccessRequest) (GetMeetingAccessInput, error) {
	var out GetMeetingAccessInput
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

func ToGetMeetingAccessResponse(value *i.MeetingAccess) (*pb.GetMeetingAccessResponse, error) {
	if value == nil {
		return nil, status.Error(codes.Internal, "missing meeting access")
	}
	return &pb.GetMeetingAccessResponse{JoinUrl: value.JoinURL, Token: value.Token, Instructions: value.Instructions}, nil
}
