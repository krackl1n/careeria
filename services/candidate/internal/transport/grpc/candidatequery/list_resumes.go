package candidatequery

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) ListResumes(ctx context.Context, req *pb.ListResumesRequest) (*pb.ListResumesResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, apperr.Wrap("candidatequery.ListResumes", err)
	}

	input, err := converter.ToListResumesInput(actor, req)
	if err != nil {
		return nil, apperr.Wrap("candidatequery.ListResumes", err)
	}

	result, err := h.service.ListResumes(ctx, input.ActorID, input.ResourceID, input.Limit, input.Cursor)
	if err != nil {
		return nil, apperr.Wrap("candidatequery.ListResumes", err)
	}

	return converter.ToListResumesResponse(result, input)
}
