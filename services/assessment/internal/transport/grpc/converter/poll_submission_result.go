package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
)

type PollSubmissionResultInput struct {
	SessionID    uuid.UUID
	SubmissionID uuid.UUID
}

func ToPollSubmissionResultInput(req *pb.PollSubmissionResultRequest) (PollSubmissionResultInput, error) {
	var out PollSubmissionResultInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.SessionID, err = requestUUID(req.GetSessionId(), "session_id")
	if err != nil {
		return out, err
	}

	out.SubmissionID, err = requestUUID(req.GetSubmissionId(), "submission_id")
	if err != nil {
		return out, err
	}

	return out, nil
}

func FromPollSubmissionResultOutput(value readmodel.SubmissionResult) (*pb.PollSubmissionResultResponse, error) {
	resultSubmission, err := protoSubmission(value)
	if err != nil {
		return nil, err
	}

	return &pb.PollSubmissionResultResponse{
		Submission: resultSubmission,
	}, nil
}
