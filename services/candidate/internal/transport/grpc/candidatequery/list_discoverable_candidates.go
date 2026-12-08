package candidatequery

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) ListDiscoverableCandidates(ctx context.Context, req *pb.ListDiscoverableCandidatesRequest) (*pb.ListDiscoverableCandidatesResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, apperr.Wrap("candidatequery.ListDiscoverableCandidates", err)
	}

	input, err := converter.ToListDiscoverableCandidatesInput(actor, req)
	if err != nil {
		return nil, apperr.Wrap("candidatequery.ListDiscoverableCandidates", err)
	}

	result, err := h.service.ListDiscoverableCandidates(ctx, input.ActorID, input.Limit, input.Cursor)
	if err != nil {
		return nil, apperr.Wrap("candidatequery.ListDiscoverableCandidates", err)
	}

	return converter.ToListDiscoverableCandidatesResponse(result, input)
}
