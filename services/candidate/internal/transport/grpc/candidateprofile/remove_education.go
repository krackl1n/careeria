package candidateprofile

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) RemoveEducation(ctx context.Context, req *pb.RemoveEducationRequest) (*pb.RemoveEducationResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.RemoveEducation", err)
	}

	input, err := converter.ToRemoveEducationInput(actor, req)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.RemoveEducation", err)
	}

	result, err := h.service.RemoveEducation(ctx, input.ActorID, input.CandidateID, input.ExpectedProfileVersion, input.ID, input.ExpectedVersion)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.RemoveEducation", err)
	}

	return converter.ToRemoveEducationResponse(result), nil
}
