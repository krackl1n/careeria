package filebinding

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/file/internal/transport/grpc/converter"
)

func (h *Handler) BindFile(ctx context.Context, req *pb.BindFileRequest) (*pb.BindFileResponse, error) {
	caller, err := h.callers.Caller(ctx)
	if err != nil {
		return nil, fmt.Errorf("filebinding.BindFile principal: %w", err)
	}
	input, err := converter.ToBindFileInput(req)
	if err != nil {
		return nil, fmt.Errorf("filebinding.BindFile request: %w", err)
	}
	value, version, err := h.service.BindFile(ctx, caller, input.FileID, input.OperationID, input.ExpectedFile, input.ResourceType, input.ResourceID)
	if err != nil {
		return nil, fmt.Errorf("filebinding.BindFile: %w", err)
	}
	response, err := converter.FromBindFileOutput(value, version)
	if err != nil {
		return nil, fmt.Errorf("filebinding.BindFile response: %w", err)
	}
	return response, nil
}
