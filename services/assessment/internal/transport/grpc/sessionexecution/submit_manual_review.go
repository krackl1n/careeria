package sessionexecution

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/principal"
)

func (h *Handler) SubmitManualReview(ctx context.Context, req *pb.SubmitManualReviewRequest) (*pb.SubmitManualReviewResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.SubmitManualReview principal: %w", err)
	}

	input, err := converter.ToSubmitManualReviewInput(req)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.SubmitManualReview request: %w", err)
	}

	value, version, err := h.service.SubmitManualReview(
		ctx,
		actor,
		input.SessionID,
		input.RequestID,
		input.ExpectedSessionVersion,
		input.Scores,
		input.Feedback,
	)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.SubmitManualReview: %w", err)
	}

	response, err := converter.FromSubmitManualReviewOutput(value, version)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.SubmitManualReview response: %w", err)
	}

	return response, nil
}
