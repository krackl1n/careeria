package resume

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) ActivateResumeVersion(ctx context.Context, req *pb.ActivateResumeVersionRequest) (*pb.ActivateResumeVersionResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, apperr.Wrap("resume.ActivateResumeVersion", err)
	}

	input, err := converter.ToActivateResumeVersionInput(actor, req)
	if err != nil {
		return nil, apperr.Wrap("resume.ActivateResumeVersion", err)
	}

	result, err := h.service.ActivateResumeVersion(ctx, input.ActorID, input.CandidateID, input.ExpectedProfileVersion, input.ResumeID, input.VersionID, input.ExpectedVersion, input.ExpectedDocumentVersion)
	if err != nil {
		return nil, apperr.Wrap("resume.ActivateResumeVersion", err)
	}

	return converter.ToActivateResumeVersionResponse(result), nil
}
