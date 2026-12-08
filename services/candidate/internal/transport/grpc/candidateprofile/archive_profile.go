package candidateprofile

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) ArchiveProfile(ctx context.Context, req *pb.ArchiveProfileRequest) (*pb.ArchiveProfileResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.ArchiveProfile", err)
	}

	input, err := converter.ToArchiveProfileInput(actor, req)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.ArchiveProfile", err)
	}

	result, err := h.service.ArchiveProfile(ctx, input.ActorID, input.CandidateID, input.ExpectedProfileVersion)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.ArchiveProfile", err)
	}

	return converter.ToArchiveProfileResponse(result), nil
}
