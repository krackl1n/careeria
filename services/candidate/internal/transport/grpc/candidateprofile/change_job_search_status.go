package candidateprofile

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) ChangeJobSearchStatus(ctx context.Context, req *pb.ChangeJobSearchStatusRequest) (*pb.ChangeJobSearchStatusResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.ChangeJobSearchStatus", err)
	}

	input, err := converter.ToChangeJobSearchStatusInput(actor, req)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.ChangeJobSearchStatus", err)
	}

	result, err := h.service.ChangeJobSearchStatus(ctx, input.ActorID, input.CandidateID, input.ExpectedProfileVersion, input.Status)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.ChangeJobSearchStatus", err)
	}

	return converter.ToChangeJobSearchStatusResponse(result), nil
}
