package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type SubmitFeedbackInput struct {
	InterviewID     uuid.UUID
	ExpectedVersion int64
	Score           int
	Notes           string
}

func ToSubmitFeedbackInput(req *pb.SubmitFeedbackRequest) (SubmitFeedbackInput, error) {
	var out SubmitFeedbackInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}
	var err error
	out.InterviewID, err = UUID(req.InterviewId, "interview_id")
	if err != nil {
		return out, err
	}
	out.ExpectedVersion = req.ExpectedVersion
	out.Score = int(req.Score)
	out.Notes = req.Notes
	return out, nil
}
