package candidateprofile

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) UpdateExperience(ctx context.Context, req *pb.UpdateExperienceRequest) (*pb.UpdateExperienceResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.UpdateExperience", err)
	}

	input, err := converter.ToUpdateExperienceInput(actor, req)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.UpdateExperience", err)
	}

	result, err := h.service.UpdateExperience(ctx, input.ActorID, input.CandidateID, input.ExpectedProfileVersion, input.ID, input.ExpectedVersion, input.Details)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.UpdateExperience", err)
	}

	return converter.ToUpdateExperienceResponse(result), nil
}
