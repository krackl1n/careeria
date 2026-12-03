package candidate

import (
	"context"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/candidate/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) GetResume(ctx context.Context, req *pb.GetResumeRequest) (*pb.GetResumeResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, err
	}
	input, err := converter.ToGetResumeInput(actor, req)
	if err != nil {
		return nil, err
	}
	result, err := h.queries.GetResume(ctx, input.ActorID, input.ResourceID)
	if err != nil {
		return nil, err
	}
	return converter.ToGetResumeResponse(result), nil
}
