package candidateprofile

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) AddExperience(ctx context.Context, req *pb.AddExperienceRequest) (*pb.AddExperienceResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.AddExperience", err)
	}

	input, err := converter.ToAddExperienceInput(actor, req)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.AddExperience", err)
	}

	result, err := h.service.AddExperience(ctx, input.ActorID, input.CandidateID, input.ExpectedProfileVersion, input.RequestID, input.Details)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.AddExperience", err)
	}

	return converter.ToAddExperienceResponse(result), nil
}
