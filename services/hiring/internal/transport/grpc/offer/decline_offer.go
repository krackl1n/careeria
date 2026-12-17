package offer

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/principal"
)

func (h *Handler) DeclineOffer(ctx context.Context, req *pb.DeclineOfferRequest) (*pb.DeclineOfferResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("offer.DeclineOffer principal: %w", err)
	}
	input, err := converter.ToDeclineOfferInput(req)
	if err != nil {
		return nil, fmt.Errorf("offer.DeclineOffer request: %w", err)
	}
	err = h.service.DeclineOffer(ctx, input.OfferID, actor, input.ExpectedVersion, input.ExpectedApplicationVersion, input.Reason)
	if err != nil {
		return nil, fmt.Errorf("offer.DeclineOffer: %w", err)
	}
	return &pb.DeclineOfferResponse{}, nil
}
