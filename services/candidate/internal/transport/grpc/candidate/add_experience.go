package candidate

import (
	"context"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/candidate/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) AddExperience(ctx context.Context, req *pb.AddExperienceRequest) (*pb.AddExperienceResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, err
	}
	input, err := converter.ToAddExperienceInput(actor, req)
	if err != nil {
		return nil, err
	}
	result, err := h.profiles.AddExperience(ctx, input)
	if err != nil {
		return nil, err
	}
	return converter.ToAddExperienceResponse(result), nil
}
