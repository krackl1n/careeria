package sessionexecution

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/principal"
)

func (h *Handler) PollSubmissionResult(ctx context.Context, req *pb.PollSubmissionResultRequest) (*pb.PollSubmissionResultResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.PollSubmissionResult principal: %w", err)
	}

	input, err := converter.ToPollSubmissionResultInput(req)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.PollSubmissionResult request: %w", err)
	}

	value, err := h.service.PollSubmissionResult(ctx, actor, input.SessionID, input.SubmissionID)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.PollSubmissionResult: %w", err)
	}

	response, err := converter.FromPollSubmissionResultOutput(value)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.PollSubmissionResult response: %w", err)
	}

	return response, nil
}
