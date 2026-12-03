package candidate

import (
	"context"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/candidate/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) GetCandidateProfile(ctx context.Context, req *pb.GetCandidateProfileRequest) (*pb.GetCandidateProfileResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, err
	}
	input, err := converter.ToGetCandidateProfileInput(actor, req)
	if err != nil {
		return nil, err
	}
	result, err := h.queries.GetCandidateProfile(ctx, input.ActorID, input.ResourceID)
	if err != nil {
		return nil, err
	}
	return converter.ToGetCandidateProfileResponse(result), nil
}
