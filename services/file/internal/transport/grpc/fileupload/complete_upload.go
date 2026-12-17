package fileupload

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/file/internal/transport/grpc/converter"
)

func (h *Handler) CompleteUpload(ctx context.Context, req *pb.CompleteUploadRequest) (*pb.CompleteUploadResponse, error) {
	caller, err := h.callers.Caller(ctx)
	if err != nil {
		return nil, fmt.Errorf("fileupload.CompleteUpload principal: %w", err)
	}
	input, err := converter.ToCompleteUploadInput(req)
	if err != nil {
		return nil, fmt.Errorf("fileupload.CompleteUpload request: %w", err)
	}
	value, err := h.service.CompleteUpload(ctx, caller, input.SessionID, input.ExpectedSession, input.ExpectedFile)
	if err != nil {
		return nil, fmt.Errorf("fileupload.CompleteUpload: %w", err)
	}
	response, err := converter.FromCompleteUploadOutput(value)
	if err != nil {
		return nil, fmt.Errorf("fileupload.CompleteUpload response: %w", err)
	}
	return response, nil
}
