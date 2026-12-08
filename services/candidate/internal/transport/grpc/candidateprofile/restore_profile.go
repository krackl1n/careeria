package candidateprofile

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) RestoreProfile(ctx context.Context, req *pb.RestoreProfileRequest) (*pb.RestoreProfileResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.RestoreProfile", err)
	}

	input, err := converter.ToRestoreProfileInput(actor, req)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.RestoreProfile", err)
	}

	result, err := h.service.ReactivateProfile(ctx, input.ActorID, input.CandidateID, input.ExpectedProfileVersion)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.RestoreProfile", err)
	}

	return converter.ToRestoreProfileResponse(result), nil
}
