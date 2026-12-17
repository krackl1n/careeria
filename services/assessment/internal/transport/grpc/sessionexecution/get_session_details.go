package sessionexecution

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/principal"
)

func (h *Handler) GetSessionDetails(ctx context.Context, req *pb.GetSessionDetailsRequest) (*pb.GetSessionDetailsResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.GetSessionDetails principal: %w", err)
	}

	input, err := converter.ToGetSessionDetailsInput(req)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.GetSessionDetails request: %w", err)
	}

	value, err := h.service.GetSessionDetails(ctx, actor, input.SessionID)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.GetSessionDetails: %w", err)
	}

	response, err := converter.FromGetSessionDetailsOutput(value)
	if err != nil {
		return nil, fmt.Errorf("sessionexecution.GetSessionDetails response: %w", err)
	}

	return response, nil
}
