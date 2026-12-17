package fileupload

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/file/internal/transport/grpc/converter"
)

func (h *Handler) GetFileStatus(ctx context.Context, req *pb.GetFileStatusRequest) (*pb.GetFileStatusResponse, error) {
	caller, err := h.callers.Caller(ctx)
	if err != nil {
		return nil, fmt.Errorf("fileupload.GetFileStatus principal: %w", err)
	}
	input, err := converter.ToGetFileStatusInput(req)
	if err != nil {
		return nil, fmt.Errorf("fileupload.GetFileStatus request: %w", err)
	}
	value, err := h.service.GetFileStatus(ctx, caller, input.FileID, input.BindingID)
	if err != nil {
		return nil, fmt.Errorf("fileupload.GetFileStatus: %w", err)
	}
	response, err := converter.FromGetFileStatusOutput(value)
	if err != nil {
		return nil, fmt.Errorf("fileupload.GetFileStatus response: %w", err)
	}
	return response, nil
}
