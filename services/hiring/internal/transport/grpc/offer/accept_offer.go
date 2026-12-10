package offer

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/principal"
)

func (h *Handler) AcceptOffer(ctx context.Context, req *pb.AcceptOfferRequest) (*pb.AcceptOfferResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("offer.AcceptOffer principal: %w", err)
	}
	input, err := converter.ToAcceptOfferInput(req)
	if err != nil {
		return nil, fmt.Errorf("offer.AcceptOffer request: %w", err)
	}
	err = h.service.AcceptOffer(ctx, input.OfferID, actor, input.ExpectedVersion, input.ExpectedApplicationVersion)
	if err != nil {
		return nil, fmt.Errorf("offer.AcceptOffer: %w", err)
	}
	return &pb.AcceptOfferResponse{}, nil
}
