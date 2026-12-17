package sessionexecution

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/principal"
)

func (h *Handler) InitializeLiveCoding(ctx context.Context, req *pb.InitializeLiveCodingRequest) (*pb.InitializeLiveCodingResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.InitializeLiveCoding principal: %w", err)
	}

	input, err := converter.ToInitializeLiveCodingInput(req)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.InitializeLiveCoding request: %w", err)
	}

	value, err := h.service.InitializeLiveCoding(ctx, actor, input.SessionID)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.InitializeLiveCoding: %w", err)
	}

	response, err := converter.FromInitializeLiveCodingOutput(value)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.InitializeLiveCoding response: %w", err)
	}

	return response, nil
}
