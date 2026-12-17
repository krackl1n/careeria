package offer

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/principal"
)

func (h *Handler) SendOffer(ctx context.Context, req *pb.SendOfferRequest) (*pb.SendOfferResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("offer.SendOffer principal: %w", err)
	}
	input, err := converter.ToSendOfferInput(req)
	if err != nil {
		return nil, fmt.Errorf("offer.SendOffer request: %w", err)
	}
	err = h.service.SendOffer(ctx, input.OfferID, actor, input.ExpectedVersion)
	if err != nil {
		return nil, fmt.Errorf("offer.SendOffer: %w", err)
	}
	return &pb.SendOfferResponse{}, nil
}
