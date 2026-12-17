package offer

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/principal"
)

func (h *Handler) GetOfferByApplication(ctx context.Context, req *pb.GetOfferByApplicationRequest) (*pb.GetOfferByApplicationResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("offer.GetOfferByApplication principal: %w", err)
	}
	input, err := converter.ToGetOfferByApplicationInput(req)
	if err != nil {
		return nil, fmt.Errorf("offer.GetOfferByApplication request: %w", err)
	}
	result, err := h.service.GetOfferByApplication(ctx, input.ApplicationID, actor)
	if err != nil {
		return nil, fmt.Errorf("offer.GetOfferByApplication: %w", err)
	}
	return converter.ToGetOfferByApplicationResponse(result)
}
