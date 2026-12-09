package candidatequery

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) GetCandidateProfile(ctx context.Context, req *pb.GetCandidateProfileRequest) (*pb.GetCandidateProfileResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, apperr.Wrap("candidatequery.GetCandidateProfile", err)
	}

	input, err := converter.ToGetCandidateProfileInput(actor, req)
	if err != nil {
		return nil, apperr.Wrap("candidatequery.GetCandidateProfile", err)
	}

	result, err := h.service.GetCandidateProfile(ctx, input.ActorID, input.ResourceID)
	if err != nil {
		return nil, apperr.Wrap("candidatequery.GetCandidateProfile", err)
	}

	return converter.ToGetCandidateProfileResponse(result), nil
}
