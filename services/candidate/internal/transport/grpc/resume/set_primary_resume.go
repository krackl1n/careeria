package resume

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) SetPrimaryResume(ctx context.Context, req *pb.SetPrimaryResumeRequest) (*pb.SetPrimaryResumeResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, apperr.Wrap("resume.SetPrimaryResume", err)
	}

	input, err := converter.ToSetPrimaryResumeInput(actor, req)
	if err != nil {
		return nil, apperr.Wrap("resume.SetPrimaryResume", err)
	}

	result, err := h.service.SetPrimaryResume(ctx, input.ActorID, input.CandidateID, input.ExpectedProfileVersion, input.ResumeID, input.ExpectedVersion, input.ExpectedResumeVersion, input.ExpectedDocumentVersion)
	if err != nil {
		return nil, apperr.Wrap("resume.SetPrimaryResume", err)
	}

	return converter.ToSetPrimaryResumeResponse(result), nil
}
