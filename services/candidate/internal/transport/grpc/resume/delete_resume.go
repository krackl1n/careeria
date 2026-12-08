package resume

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) DeleteResume(ctx context.Context, req *pb.DeleteResumeRequest) (*pb.DeleteResumeResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, apperr.Wrap("resume.DeleteResume", err)
	}

	input, err := converter.ToDeleteResumeInput(actor, req)
	if err != nil {
		return nil, apperr.Wrap("resume.DeleteResume", err)
	}

	result, err := h.service.DeleteResume(ctx, input.ActorID, input.CandidateID, input.ExpectedProfileVersion, input.ResumeID, input.ExpectedVersion, input.ExpectedPreferenceVersion)
	if err != nil {
		return nil, apperr.Wrap("resume.DeleteResume", err)
	}

	return converter.ToDeleteResumeResponse(result), nil
}
