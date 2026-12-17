package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/grading"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/review"
)

type SubmitManualReviewInput struct {
	SessionID              uuid.UUID
	RequestID              uuid.UUID
	ExpectedSessionVersion int64
	Scores                 []grading.ReviewScore
	Feedback               string
}

func ToSubmitManualReviewInput(req *pb.SubmitManualReviewRequest) (SubmitManualReviewInput, error) {
	var out SubmitManualReviewInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}

	var err error
	out.SessionID, err = requestUUID(req.GetSessionId(), "session_id")
	if err != nil {
		return out, err
	}

	out.RequestID, err = requestUUID(req.GetCreateRequestId(), "create_request_id")
	if err != nil {
		return out, err
	}

	out.ExpectedSessionVersion = req.GetExpectedSessionVersion()

	out.Scores = reviewScores(req.GetScores())

	out.Feedback = req.GetFeedback()

	return out, nil
}

func FromSubmitManualReviewOutput(value *review.Review, version int64) (*pb.SubmitManualReviewResponse, error) {
	resultReview, err := protoReview(value)
	if err != nil {
		return nil, err
	}

	return &pb.SubmitManualReviewResponse{
		Review:         resultReview,
		SessionVersion: version,
	}, nil
}
