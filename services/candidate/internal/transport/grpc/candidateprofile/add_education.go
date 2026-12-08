package candidateprofile

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) AddEducation(ctx context.Context, req *pb.AddEducationRequest) (*pb.AddEducationResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.AddEducation", err)
	}

	input, err := converter.ToAddEducationInput(actor, req)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.AddEducation", err)
	}

	result, err := h.service.AddEducation(ctx, input.ActorID, input.CandidateID, input.ExpectedProfileVersion, input.RequestID, input.Details)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.AddEducation", err)
	}

	return converter.ToAddEducationResponse(result), nil
}
