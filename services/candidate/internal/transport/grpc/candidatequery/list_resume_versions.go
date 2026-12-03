package candidatequery

import (
	"context"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) ListResumeVersions(ctx context.Context, req *pb.ListResumeVersionsRequest) (*pb.ListResumeVersionsResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, err
	}

	input, err := converter.ToListResumeVersionsInput(actor, req)
	if err != nil {
		return nil, err
	}

	result, err := h.service.ListResumeVersions(ctx, input.ActorID, input.ResourceID, input.Limit, input.BeforeOrdinal)
	if err != nil {
		return nil, err
	}

	return converter.ToListResumeVersionsResponse(result, input)
}
