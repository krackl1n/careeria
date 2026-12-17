package interview

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/principal"
)

func (h *Handler) SubmitFeedback(ctx context.Context, req *pb.SubmitFeedbackRequest) (*pb.SubmitFeedbackResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("interview.SubmitFeedback principal: %w", err)
	}
	input, err := converter.ToSubmitFeedbackInput(req)
	if err != nil {
		return nil, fmt.Errorf("interview.SubmitFeedback request: %w", err)
	}
	err = h.service.SubmitFeedback(ctx, input.InterviewID, actor, input.ExpectedVersion, input.Score, input.Notes)
	if err != nil {
		return nil, fmt.Errorf("interview.SubmitFeedback: %w", err)
	}
	return &pb.SubmitFeedbackResponse{}, nil
}
