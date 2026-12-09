package application

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/principal"
)

func (h *Handler) WithdrawApplication(ctx context.Context, req *pb.WithdrawApplicationRequest) (*pb.WithdrawApplicationResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("application.WithdrawApplication principal: %w", err)
	}
	input, err := converter.ToWithdrawApplicationInput(req)
	if err != nil {
		return nil, fmt.Errorf("application.WithdrawApplication request: %w", err)
	}
	err = h.service.WithdrawApplication(ctx, input.ApplicationID, actor, input.ExpectedVersion, input.Reason)
	if err != nil {
		return nil, fmt.Errorf("application.WithdrawApplication: %w", err)
	}
	return &pb.WithdrawApplicationResponse{}, nil
}
