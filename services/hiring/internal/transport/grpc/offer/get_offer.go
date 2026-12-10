package offer

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/principal"
)

func (h *Handler) GetOffer(ctx context.Context, req *pb.GetOfferRequest) (*pb.GetOfferResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("offer.GetOffer principal: %w", err)
	}
	input, err := converter.ToGetOfferInput(req)
	if err != nil {
		return nil, fmt.Errorf("offer.GetOffer request: %w", err)
	}
	result, err := h.service.GetOffer(ctx, input.OfferID, actor)
	if err != nil {
		return nil, fmt.Errorf("offer.GetOffer: %w", err)
	}
	return converter.ToGetOfferResponse(result)
}
