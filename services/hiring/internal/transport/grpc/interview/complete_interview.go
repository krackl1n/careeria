package interview

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/principal"
)

func (h *Handler) CompleteInterview(ctx context.Context, req *pb.CompleteInterviewRequest) (*pb.CompleteInterviewResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("interview.CompleteInterview principal: %w", err)
	}
	input, err := converter.ToCompleteInterviewInput(req)
	if err != nil {
		return nil, fmt.Errorf("interview.CompleteInterview request: %w", err)
	}
	err = h.service.CompleteInterview(ctx, input.InterviewID, actor, input.ExpectedVersion)
	if err != nil {
		return nil, fmt.Errorf("interview.CompleteInterview: %w", err)
	}
	return &pb.CompleteInterviewResponse{}, nil
}
