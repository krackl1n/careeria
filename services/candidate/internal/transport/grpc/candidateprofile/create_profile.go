package candidateprofile

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) CreateProfile(ctx context.Context, req *pb.CreateProfileRequest) (*pb.CreateProfileResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.CreateProfile", err)
	}

	input, err := converter.ToCreateProfileInput(actor, req)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.CreateProfile", err)
	}

	result, err := h.service.CreateProfile(ctx, input.ActorID, input.RequestID, input.Details)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.CreateProfile", err)
	}

	return converter.ToCreateProfileResponse(result), nil
}
