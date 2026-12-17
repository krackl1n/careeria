package sessionexecution

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/principal"
)

func (h *Handler) FinalizeSession(ctx context.Context, req *pb.FinalizeSessionRequest) (*pb.FinalizeSessionResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.FinalizeSession principal: %w", err)
	}

	input, err := converter.ToFinalizeSessionInput(req)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.FinalizeSession request: %w", err)
	}

	value, err := h.service.FinalizeSession(ctx, actor, input.SessionID, input.ExpectedVersion)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.FinalizeSession: %w", err)
	}

	response, err := converter.FromFinalizeSessionOutput(value)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.FinalizeSession response: %w", err)
	}

	return response, nil
}
