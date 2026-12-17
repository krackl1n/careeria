package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/grading"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/review"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/score"
)

func reviewScores(values []*pb.ReviewScoreInput) []grading.ReviewScore {
	items := make([]grading.ReviewScore, len(values))
	for i, value := range values {
		items[i] = grading.ReviewScore{
			CriterionKey: value.GetCriterionKey(),
			Score:        score.Percentage(value.GetScoreBasisPoints()),
		}
	}

	return items
}

func protoReview(value *review.Review) (*pb.ManualReview, error) {
	if value == nil || value.ID == uuid.Nil || value.SessionID == uuid.Nil || value.ReviewerIdentityID == uuid.Nil {
		return nil, status.Error(codes.Internal, "missing manual review")
	}

	created, err := responseTime(value.CreatedAt)
	if err != nil {
		return nil, err
	}

	updated, err := responseTime(value.UpdatedAt)
	if err != nil {
		return nil, err
	}

	scores := make([]*pb.ReviewScore, len(value.Scores))
	for i, item := range value.Scores {
		scores[i] = &pb.ReviewScore{
			CriterionKey:     item.CriterionKey,
			ScoreBasisPoints: uint32(item.Score),
		}
	}

	return &pb.ManualReview{
		Id:                 value.ID.String(),
		SessionId:          value.SessionID.String(),
		ReviewerIdentityId: value.ReviewerIdentityID.String(),
		Scores:             scores,
		Feedback:           value.Feedback,
		Version:            value.Version,
		CreatedAt:          created,
		UpdatedAt:          updated,
	}, nil
}
