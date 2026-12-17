package sessionexecution

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/principal"
)

func (h *Handler) StartSession(ctx context.Context, req *pb.StartSessionRequest) (*pb.StartSessionResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.StartSession principal: %w", err)
	}

	input, err := converter.ToStartSessionInput(req)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.StartSession request: %w", err)
	}

	value, err := h.service.StartSession(ctx, actor, input.SessionID, input.ExpectedVersion)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.StartSession: %w", err)
	}

	response, err := converter.FromStartSessionOutput(value)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.StartSession response: %w", err)
	}

	return response, nil
}
