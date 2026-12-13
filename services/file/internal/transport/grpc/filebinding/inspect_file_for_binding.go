package filebinding

import (
	"context"
	"fmt"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/file/internal/transport/grpc/converter"
)

func (h *Handler) InspectFileForBinding(ctx context.Context, req *pb.InspectFileForBindingRequest) (*pb.InspectFileForBindingResponse, error) {
	caller, err := h.callers.Caller(ctx)
	if err != nil {
		return nil, fmt.Errorf("InspectFileForBinding caller: %w", err)
	}
	input, err := converter.ToBindingInspectionInput(req)
	if err != nil {
		return nil, fmt.Errorf("InspectFileForBinding input: %w", err)
	}
	f, err := h.service.InspectFileForBinding(ctx, caller, input.FileID, input.ResourceType, input.ResourceID)
	if err != nil {
		return nil, fmt.Errorf("InspectFileForBinding: %w", err)
	}
	return converter.FromBindingInspectionOutput(f)
}
