package resume

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) CancelResumeUpload(ctx context.Context, req *pb.CancelResumeUploadRequest) (*pb.CancelResumeUploadResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, apperr.Wrap("resume.CancelResumeUpload", err)
	}

	input, err := converter.ToCancelResumeUploadInput(actor, req)
	if err != nil {
		return nil, apperr.Wrap("resume.CancelResumeUpload", err)
	}

	result, err := h.service.CancelResumeUpload(ctx, input.ActorID, input.CandidateID, input.VersionID, input.ExpectedVersion)
	if err != nil {
		return nil, apperr.Wrap("resume.CancelResumeUpload", err)
	}

	return converter.ToCancelResumeUploadResponse(result), nil
}
