package fileupload

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/file/internal/transport/grpc/converter"
)

func (h *Handler) BeginUpload(ctx context.Context, req *pb.BeginUploadRequest) (*pb.BeginUploadResponse, error) {
	caller, err := h.callers.Caller(ctx)
	if err != nil {
		return nil, fmt.Errorf("fileupload.BeginUpload principal: %w", err)
	}
	input, err := converter.ToBeginUploadInput(req)
	if err != nil {
		return nil, fmt.Errorf("fileupload.BeginUpload request: %w", err)
	}
	value, first, err := h.service.BeginUpload(
		ctx,
		caller,
		input.OperationID,
		input.OwnerIdentityID,
		input.Purpose,
		input.Filename,
		input.ResourceType,
		input.ResourceID,
		input.Declared,
	)
	if err != nil {
		return nil, fmt.Errorf("fileupload.BeginUpload: %w", err)
	}
	response, err := converter.FromBeginUploadOutput(value, first)
	if err != nil {
		return nil, fmt.Errorf("fileupload.BeginUpload response: %w", err)
	}
	return response, nil
}
