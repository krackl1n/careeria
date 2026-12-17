package sessionexecution

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/principal"
)

func (h *Handler) SubmitTaskSolution(ctx context.Context, req *pb.SubmitTaskSolutionRequest) (*pb.SubmitTaskSolutionResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.SubmitTaskSolution principal: %w", err)
	}

	input, err := converter.ToSubmitTaskSolutionInput(req)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.SubmitTaskSolution request: %w", err)
	}

	value, version, err := h.service.SubmitTaskSolution(
		ctx,
		actor,
		input.SessionID,
		input.TaskID,
		input.RequestID,
		input.ExpectedSessionVersion,
		input.Language,
		input.SourceCode,
	)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.SubmitTaskSolution: %w", err)
	}

	response, err := converter.FromSubmitTaskSolutionOutput(value, version)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.SubmitTaskSolution response: %w", err)
	}

	return response, nil
}
