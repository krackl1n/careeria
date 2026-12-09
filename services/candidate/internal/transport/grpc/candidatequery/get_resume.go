package candidatequery

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) GetResume(ctx context.Context, req *pb.GetResumeRequest) (*pb.GetResumeResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, apperr.Wrap("candidatequery.GetResume", err)
	}

	input, err := converter.ToGetResumeInput(actor, req)
	if err != nil {
		return nil, apperr.Wrap("candidatequery.GetResume", err)
	}

	result, err := h.service.GetResume(ctx, input.ActorID, input.ResourceID)
	if err != nil {
		return nil, apperr.Wrap("candidatequery.GetResume", err)
	}

	return converter.ToGetResumeResponse(result), nil
}
