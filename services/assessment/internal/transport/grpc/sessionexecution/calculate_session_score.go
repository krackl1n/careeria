package sessionexecution

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/principal"
)

func (h *Handler) CalculateSessionScore(ctx context.Context, req *pb.CalculateSessionScoreRequest) (*pb.CalculateSessionScoreResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.CalculateSessionScore principal: %w", err)
	}

	input, err := converter.ToCalculateSessionScoreInput(req)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.CalculateSessionScore request: %w", err)
	}

	value, err := h.service.CalculateSessionScore(ctx, actor, input.SessionID, input.ExpectedVersion)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.CalculateSessionScore: %w", err)
	}

	response, err := converter.FromCalculateSessionScoreOutput(value)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.CalculateSessionScore response: %w", err)
	}

	return response, nil
}
