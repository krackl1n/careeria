package resume

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) BeginResumeUpload(ctx context.Context, req *pb.BeginResumeUploadRequest) (*pb.BeginResumeUploadResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, apperr.Wrap("resume.BeginResumeUpload", err)
	}

	input, err := converter.ToBeginResumeUploadInput(actor, req)
	if err != nil {
		return nil, apperr.Wrap("resume.BeginResumeUpload", err)
	}

	result, err := h.service.BeginResumeUpload(ctx, input.ActorID, input.CandidateID, input.ExpectedProfileVersion, input.OperationID, input.Title, input.Language, input.OriginalFilename)
	if err != nil {
		return nil, apperr.Wrap("resume.BeginResumeUpload", err)
	}

	return converter.ToBeginResumeUploadResponse(result), nil
}
