package candidatequery

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) ListResumeVersions(ctx context.Context, req *pb.ListResumeVersionsRequest) (*pb.ListResumeVersionsResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, apperr.Wrap("candidatequery.ListResumeVersions", err)
	}

	input, err := converter.ToListResumeVersionsInput(actor, req)
	if err != nil {
		return nil, apperr.Wrap("candidatequery.ListResumeVersions", err)
	}

	result, err := h.service.ListResumeVersions(ctx, input.ActorID, input.ResourceID, input.Limit, input.BeforeOrdinal)
	if err != nil {
		return nil, apperr.Wrap("candidatequery.ListResumeVersions", err)
	}

	return converter.ToListResumeVersionsResponse(result, input)
}
