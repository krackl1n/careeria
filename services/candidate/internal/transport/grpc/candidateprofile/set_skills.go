package candidateprofile

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) SetSkills(ctx context.Context, req *pb.SetSkillsRequest) (*pb.SetSkillsResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.SetSkills", err)
	}

	input, err := converter.ToSetSkillsInput(actor, req)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.SetSkills", err)
	}

	result, err := h.service.SetSkills(ctx, input.ActorID, input.CandidateID, input.ExpectedProfileVersion, input.ExpectedVersion, input.Skills)
	if err != nil {
		return nil, apperr.Wrap("candidateprofile.SetSkills", err)
	}

	return converter.ToSetSkillsResponse(result), nil
}
