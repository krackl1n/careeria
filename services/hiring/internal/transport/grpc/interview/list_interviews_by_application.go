package interview

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/principal"
)

func (h *Handler) ListInterviewsByApplication(ctx context.Context, req *pb.ListInterviewsByApplicationRequest) (*pb.ListInterviewsByApplicationResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("interview.ListInterviewsByApplication principal: %w", err)
	}
	input, err := converter.ToListInterviewsByApplicationInput(req)
	if err != nil {
		return nil, fmt.Errorf("interview.ListInterviewsByApplication request: %w", err)
	}
	result, err := h.service.ListInterviewsByApplication(ctx, input.ApplicationID, actor)
	if err != nil {
		return nil, fmt.Errorf("interview.ListInterviewsByApplication: %w", err)
	}
	return converter.ToListInterviewsByApplicationResponse(result)
}
