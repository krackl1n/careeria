package application

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/principal"
)

func (h *Handler) RejectApplication(ctx context.Context, req *pb.RejectApplicationRequest) (*pb.RejectApplicationResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("application.RejectApplication principal: %w", err)
	}
	input, err := converter.ToRejectApplicationInput(req)
	if err != nil {
		return nil, fmt.Errorf("application.RejectApplication request: %w", err)
	}
	err = h.service.RejectApplication(ctx, input.ApplicationID, actor, input.ExpectedVersion, input.Code, input.Comment)
	if err != nil {
		return nil, fmt.Errorf("application.RejectApplication: %w", err)
	}
	return &pb.RejectApplicationResponse{}, nil
}
