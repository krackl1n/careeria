package resume

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) RenameResume(ctx context.Context, req *pb.RenameResumeRequest) (*pb.RenameResumeResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, apperr.Wrap("resume.RenameResume", err)
	}

	input, err := converter.ToRenameResumeInput(actor, req)
	if err != nil {
		return nil, apperr.Wrap("resume.RenameResume", err)
	}

	result, err := h.service.RenameResume(ctx, input.ActorID, input.CandidateID, input.ExpectedProfileVersion, input.ResumeID, input.ExpectedVersion, input.Title)
	if err != nil {
		return nil, apperr.Wrap("resume.RenameResume", err)
	}

	return converter.ToRenameResumeResponse(result), nil
}
