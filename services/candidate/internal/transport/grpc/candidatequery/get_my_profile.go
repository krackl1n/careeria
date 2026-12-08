package candidatequery

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) GetMyProfile(ctx context.Context, req *pb.GetMyProfileRequest) (*pb.GetMyProfileResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, apperr.Wrap("candidatequery.GetMyProfile", err)
	}

	input, err := converter.ToGetMyProfileInput(actor, req)
	if err != nil {
		return nil, apperr.Wrap("candidatequery.GetMyProfile", err)
	}

	result, err := h.service.GetMyProfile(ctx, input.ActorID)
	if err != nil {
		return nil, apperr.Wrap("candidatequery.GetMyProfile", err)
	}

	return converter.ToGetMyProfileResponse(result), nil
}
