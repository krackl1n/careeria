package fileupload

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/file/internal/transport/grpc/converter"
)

func (h *Handler) GetUploadOperation(ctx context.Context, req *pb.GetUploadOperationRequest) (*pb.GetUploadOperationResponse, error) {
	caller, err := h.callers.Caller(ctx)
	if err != nil {
		return nil, fmt.Errorf("fileupload.GetUploadOperation principal: %w", err)
	}
	input, err := converter.ToGetUploadOperationInput(req)
	if err != nil {
		return nil, fmt.Errorf("fileupload.GetUploadOperation request: %w", err)
	}
	value, err := h.service.GetUploadOperation(ctx, caller, input.OperationID)
	if err != nil {
		return nil, fmt.Errorf("fileupload.GetUploadOperation: %w", err)
	}
	response, err := converter.FromGetUploadOperationOutput(value)
	if err != nil {
		return nil, fmt.Errorf("fileupload.GetUploadOperation response: %w", err)
	}
	return response, nil
}
