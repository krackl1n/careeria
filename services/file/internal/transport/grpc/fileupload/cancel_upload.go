package fileupload

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/file/internal/transport/grpc/converter"
)

func (h *Handler) CancelUpload(ctx context.Context, req *pb.CancelUploadRequest) (*pb.CancelUploadResponse, error) {
	caller, err := h.callers.Caller(ctx)
	if err != nil {
		return nil, fmt.Errorf("fileupload.CancelUpload principal: %w", err)
	}
	input, err := converter.ToCancelUploadInput(req)
	if err != nil {
		return nil, fmt.Errorf("fileupload.CancelUpload request: %w", err)
	}
	value, err := h.service.CancelUpload(ctx, caller, input.SessionID, input.ExpectedSession, input.ExpectedFile)
	if err != nil {
		return nil, fmt.Errorf("fileupload.CancelUpload: %w", err)
	}
	response, err := converter.FromCancelUploadOutput(value)
	if err != nil {
		return nil, fmt.Errorf("fileupload.CancelUpload response: %w", err)
	}
	return response, nil
}
