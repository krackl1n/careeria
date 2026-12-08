package candidateprofile

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) ChangeVisibility(ctx context.Context, req *pb.ChangeVisibilityRequest) (*pb.ChangeVisibilityResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.ChangeVisibility", err)
	}

	input, err := converter.ToChangeVisibilityInput(actor, req)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.ChangeVisibility", err)
	}

	result, err := h.service.ChangeVisibility(ctx, input.ActorID, input.CandidateID, input.ExpectedProfileVersion, input.Visibility, input.Contacts)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.ChangeVisibility", err)
	}

	return converter.ToChangeVisibilityResponse(result), nil
}
