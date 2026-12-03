package candidate

import (
	"context"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/candidate/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) GetMyProfile(ctx context.Context, req *pb.GetMyProfileRequest) (*pb.GetMyProfileResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, err
	}
	input, err := converter.ToGetMyProfileInput(actor, req)
	if err != nil {
		return nil, err
	}
	result, err := h.queries.GetMyProfile(ctx, input.ActorID)
	if err != nil {
		return nil, err
	}
	return converter.ToGetMyProfileResponse(result), nil
}
