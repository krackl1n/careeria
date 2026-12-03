package candidate

import (
	"context"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/candidate/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) SetSkills(ctx context.Context, req *pb.SetSkillsRequest) (*pb.SetSkillsResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, err
	}
	input, err := converter.ToSetSkillsInput(actor, req)
	if err != nil {
		return nil, err
	}
	result, err := h.profiles.SetSkills(ctx, input)
	if err != nil {
		return nil, err
	}
	return converter.ToSetSkillsResponse(result), nil
}
