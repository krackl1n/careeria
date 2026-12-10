package application

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/principal"
)

func (h *Handler) GetApplication(ctx context.Context, req *pb.GetApplicationRequest) (*pb.GetApplicationResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("application.GetApplication principal: %w", err)
	}
	input, err := converter.ToGetApplicationInput(req)
	if err != nil {
		return nil, fmt.Errorf("application.GetApplication request: %w", err)
	}
	result, err := h.service.GetApplication(ctx, input.ApplicationID, actor)
	if err != nil {
		return nil, fmt.Errorf("application.GetApplication: %w", err)
	}
	return converter.ToGetApplicationResponse(result)
}
