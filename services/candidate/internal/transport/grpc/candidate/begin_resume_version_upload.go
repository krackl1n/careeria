package candidate

import (
	"context"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/candidate/converter"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
)

func (h *Handler) BeginResumeVersionUpload(ctx context.Context, req *pb.BeginResumeVersionUploadRequest) (*pb.BeginResumeVersionUploadResponse, error) {
	actor, err := principal.Actor(ctx)
	if err != nil {
		return nil, err
	}
	input, err := converter.ToBeginResumeVersionUploadInput(actor, req)
	if err != nil {
		return nil, err
	}
	result, err := h.resumes.BeginResumeVersionUpload(ctx, input)
	if err != nil {
		return nil, err
	}
	return converter.ToBeginResumeVersionUploadResponse(result), nil
}
