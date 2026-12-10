package offer

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/principal"
)

func (h *Handler) RevokeOffer(ctx context.Context, req *pb.RevokeOfferRequest) (*pb.RevokeOfferResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, fmt.Errorf("offer.RevokeOffer principal: %w", err)
	}
	input, err := converter.ToRevokeOfferInput(req)
	if err != nil {
		return nil, fmt.Errorf("offer.RevokeOffer request: %w", err)
	}
	err = h.service.RevokeOffer(ctx, input.OfferID, actor, input.ExpectedVersion, input.ExpectedApplicationVersion, input.Reason)
	if err != nil {
		return nil, fmt.Errorf("offer.RevokeOffer: %w", err)
	}
	return &pb.RevokeOfferResponse{}, nil
}
