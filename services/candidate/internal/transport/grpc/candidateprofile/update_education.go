package candidateprofile

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) UpdateEducation(ctx context.Context, req *pb.UpdateEducationRequest) (*pb.UpdateEducationResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.UpdateEducation", err)
	}

	input, err := converter.ToUpdateEducationInput(actor, req)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.UpdateEducation", err)
	}

	result, err := h.service.UpdateEducation(ctx, input.ActorID, input.CandidateID, input.ExpectedProfileVersion, input.ID, input.ExpectedVersion, input.Details)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.UpdateEducation", err)
	}

	return converter.ToUpdateEducationResponse(result), nil
}
