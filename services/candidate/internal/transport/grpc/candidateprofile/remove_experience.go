package candidateprofile

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) RemoveExperience(ctx context.Context, req *pb.RemoveExperienceRequest) (*pb.RemoveExperienceResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.RemoveExperience", err)
	}

	input, err := converter.ToRemoveExperienceInput(actor, req)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.RemoveExperience", err)
	}

	result, err := h.service.RemoveExperience(ctx, input.ActorID, input.CandidateID, input.ExpectedProfileVersion, input.ID, input.ExpectedVersion)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.RemoveExperience", err)
	}

	return converter.ToRemoveExperienceResponse(result), nil
}
