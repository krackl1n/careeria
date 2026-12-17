package filebinding

import (
	"context"
	"fmt"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/file/internal/transport/grpc/converter"
)

func (h *Handler) GetFileBinding(ctx context.Context, req *pb.GetFileBindingRequest) (*pb.GetFileBindingResponse, error) {
	caller, err := h.callers.Caller(ctx)
	if err != nil {
		return nil, fmt.Errorf("GetFileBinding caller: %w", err)
	}
	input, err := converter.ToGetFileBindingInput(req)
	if err != nil {
		return nil, fmt.Errorf("GetFileBinding input: %w", err)
	}
	f, b, err := h.service.GetFileBinding(ctx, caller, input.FileID, input.BindingID)
	if err != nil {
		return nil, fmt.Errorf("GetFileBinding: %w", err)
	}
	return converter.FromGetFileBindingOutput(f, b)
}
