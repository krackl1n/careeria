package application

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/principal"
)

func (h *Handler) GetPipelineHistory(ctx context.Context, req *pb.GetPipelineHistoryRequest) (*pb.GetPipelineHistoryResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("application.GetPipelineHistory principal: %w", err)
	}
	input, err := converter.ToGetPipelineHistoryInput(req)
	if err != nil {
		return nil, fmt.Errorf("application.GetPipelineHistory request: %w", err)
	}
	result, err := h.service.GetPipelineHistory(ctx, input.ApplicationID, actor)
	if err != nil {
		return nil, fmt.Errorf("application.GetPipelineHistory: %w", err)
	}
	return converter.ToGetPipelineHistoryResponse(result)
}
