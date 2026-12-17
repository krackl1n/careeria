package fileupload

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/file/internal/transport/grpc/converter"
)

func (h *Handler) GetUpload(ctx context.Context, req *pb.GetUploadRequest) (*pb.GetUploadResponse, error) {
	caller, err := h.callers.Caller(ctx)
	if err != nil {
		return nil, fmt.Errorf("fileupload.GetUpload principal: %w", err)
	}
	input, err := converter.ToGetUploadInput(req)
	if err != nil {
		return nil, fmt.Errorf("fileupload.GetUpload request: %w", err)
	}
	value, err := h.service.GetUpload(ctx, caller, input.SessionID)
	if err != nil {
		return nil, fmt.Errorf("fileupload.GetUpload: %w", err)
	}
	response, err := converter.FromGetUploadOutput(value)
	if err != nil {
		return nil, fmt.Errorf("fileupload.GetUpload response: %w", err)
	}
	return response, nil
}
