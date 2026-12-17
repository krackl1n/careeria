package application

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/principal"
)

func (h *Handler) ChangeStage(ctx context.Context, req *pb.ChangeStageRequest) (*pb.ChangeStageResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("application.ChangeStage principal: %w", err)
	}
	input, err := converter.ToChangeStageInput(req)
	if err != nil {
		return nil, fmt.Errorf("application.ChangeStage request: %w", err)
	}
	err = h.service.ChangeStage(ctx, input.ApplicationID, actor, input.ExpectedVersion, input.Stage, input.Reason)
	if err != nil {
		return nil, fmt.Errorf("application.ChangeStage: %w", err)
	}
	return &pb.ChangeStageResponse{}, nil
}
