package candidateprofile

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) UpdateProfile(ctx context.Context, req *pb.UpdateProfileRequest) (*pb.UpdateProfileResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.UpdateProfile", err)
	}

	input, err := converter.ToUpdateProfileInput(actor, req)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.UpdateProfile", err)
	}

	result, err := h.service.UpdateProfile(ctx, input.ActorID, input.CandidateID, input.ExpectedProfileVersion, input.Fields, input.Values)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.UpdateProfile", err)
	}

	return converter.ToUpdateProfileResponse(result), nil
}
