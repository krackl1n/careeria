package candidate

import (
	"context"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/candidate/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) ListResumes(ctx context.Context, req *pb.ListResumesRequest) (*pb.ListResumesResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, err
	}
	input, err := converter.ToListResumesInput(actor, req)
	if err != nil {
		return nil, err
	}
	result, err := h.queries.ListResumes(ctx, input.ActorID, input.ResourceID, input.Limit, input.Cursor)
	if err != nil {
		return nil, err
	}
	return converter.ToListResumesResponse(result, input)
}
