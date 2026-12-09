package resume

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) BeginResumeVersionUpload(ctx context.Context, req *pb.BeginResumeVersionUploadRequest) (*pb.BeginResumeVersionUploadResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, apperr.Wrap("resume.BeginResumeVersionUpload", err)
	}

	input, err := converter.ToBeginResumeVersionUploadInput(actor, req)
	if err != nil {
		return nil, apperr.Wrap("resume.BeginResumeVersionUpload", err)
	}

	result, err := h.service.BeginResumeVersionUpload(ctx, input.ActorID, input.CandidateID, input.ExpectedProfileVersion, input.ResumeID, input.OperationID, input.ExpectedVersion, input.OriginalFilename)
	if err != nil {
		return nil, apperr.Wrap("resume.BeginResumeVersionUpload", err)
	}

	return converter.ToBeginResumeVersionUploadResponse(result), nil
}
