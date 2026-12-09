package candidateprofile

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) UpdatePreferences(ctx context.Context, req *pb.UpdatePreferencesRequest) (*pb.UpdatePreferencesResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.UpdatePreferences", err)
	}

	input, err := converter.ToUpdatePreferencesInput(actor, req)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.UpdatePreferences", err)
	}

	result, err := h.service.UpdatePreferences(ctx, input.ActorID, input.CandidateID, input.ExpectedProfileVersion, input.ExpectedVersion, input.Details)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.UpdatePreferences", err)
	}

	return converter.ToUpdatePreferencesResponse(result), nil
}
