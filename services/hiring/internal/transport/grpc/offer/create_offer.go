package offer

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/principal"
)

func (h *Handler) CreateOffer(ctx context.Context, req *pb.CreateOfferRequest) (*pb.CreateOfferResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("offer.CreateOffer principal: %w", err)
	}
	input, err := converter.ToCreateOfferInput(req)
	if err != nil {
		return nil, fmt.Errorf("offer.CreateOffer request: %w", err)
	}
	result, err := h.service.CreateOffer(
		ctx,
		input.ApplicationID,
		actor,
		input.ExpectedApplicationVersion,
		input.Compensation,
		input.Currency,
		input.Grade,
		input.ExpiresAt,
	)
	if err != nil {
		return nil, fmt.Errorf("offer.CreateOffer: %w", err)
	}
	return converter.ToCreateOfferResponse(result)
}
