package resume

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) CompleteResumeUpload(ctx context.Context, req *pb.CompleteResumeUploadRequest) (*pb.CompleteResumeUploadResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, apperr.Wrap("resume.CompleteResumeUpload", err)
	}

	input, err := converter.ToCompleteResumeUploadInput(actor, req)
	if err != nil {
		return nil, apperr.Wrap("resume.CompleteResumeUpload", err)
	}

	result, err := h.service.CompleteResumeUpload(ctx, input.ActorID, input.CandidateID, input.ExpectedProfileVersion, input.VersionID, input.ExpectedVersion)
	if err != nil {
		return nil, apperr.Wrap("resume.CompleteResumeUpload", err)
	}

	return converter.ToCompleteResumeUploadResponse(result), nil
}
