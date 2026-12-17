package interview

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/principal"
)

func (h *Handler) CancelInterview(ctx context.Context, req *pb.CancelInterviewRequest) (*pb.CancelInterviewResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("interview.CancelInterview principal: %w", err)
	}
	input, err := converter.ToCancelInterviewInput(req)
	if err != nil {
		return nil, fmt.Errorf("interview.CancelInterview request: %w", err)
	}
	err = h.service.CancelInterview(ctx, input.InterviewID, actor, input.ExpectedVersion, input.Reason)
	if err != nil {
		return nil, fmt.Errorf("interview.CancelInterview: %w", err)
	}
	return &pb.CancelInterviewResponse{}, nil
}
