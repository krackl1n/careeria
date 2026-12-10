package interview

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/principal"
)

func (h *Handler) GetInterview(ctx context.Context, req *pb.GetInterviewRequest) (*pb.GetInterviewResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("interview.GetInterview principal: %w", err)
	}
	input, err := converter.ToGetInterviewInput(req)
	if err != nil {
		return nil, fmt.Errorf("interview.GetInterview request: %w", err)
	}
	result, err := h.service.GetInterview(ctx, input.InterviewID, actor)
	if err != nil {
		return nil, fmt.Errorf("interview.GetInterview: %w", err)
	}
	return converter.ToGetInterviewResponse(result)
}
