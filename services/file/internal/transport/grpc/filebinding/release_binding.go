package filebinding

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/file/internal/transport/grpc/converter"
)

func (h *Handler) ReleaseBinding(ctx context.Context, req *pb.ReleaseBindingRequest) (*pb.ReleaseBindingResponse, error) {
	caller, err := h.callers.Caller(ctx)
	if err != nil {
		return nil, fmt.Errorf("filebinding.ReleaseBinding principal: %w", err)
	}
	input, err := converter.ToReleaseBindingInput(req)
	if err != nil {
		return nil, fmt.Errorf("filebinding.ReleaseBinding request: %w", err)
	}
	value, version, err := h.service.ReleaseBinding(ctx, caller, input.FileID, input.BindingID, input.OperationID, input.ExpectedFile, input.ExpectedBinding)
	if err != nil {
		return nil, fmt.Errorf("filebinding.ReleaseBinding: %w", err)
	}
	response, err := converter.FromReleaseBindingOutput(value, version)
	if err != nil {
		return nil, fmt.Errorf("filebinding.ReleaseBinding response: %w", err)
	}
	return response, nil
}
