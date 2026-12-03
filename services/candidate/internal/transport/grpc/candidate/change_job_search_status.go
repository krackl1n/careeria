package candidate

import (
	"context"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/candidate/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) ChangeJobSearchStatus(ctx context.Context, req *pb.ChangeJobSearchStatusRequest) (*pb.ChangeJobSearchStatusResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, err
	}
	input, err := converter.ToChangeJobSearchStatusInput(actor, req)
	if err != nil {
		return nil, err
	}
	result, err := h.profiles.ChangeJobSearchStatus(ctx, input)
	if err != nil {
		return nil, err
	}
	return converter.ToChangeJobSearchStatusResponse(result), nil
}
