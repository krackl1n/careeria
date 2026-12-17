package fileupload

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/file/internal/transport/grpc/converter"
)

func (h *Handler) RenewUploadURL(ctx context.Context, req *pb.RenewUploadURLRequest) (*pb.RenewUploadURLResponse, error) {
	caller, err := h.callers.Caller(ctx)
	if err != nil {
		return nil, fmt.Errorf("fileupload.RenewUploadURL principal: %w", err)
	}
	input, err := converter.ToRenewUploadURLInput(req)
	if err != nil {
		return nil, fmt.Errorf("fileupload.RenewUploadURL request: %w", err)
	}
	value, part, err := h.service.RenewUploadURL(ctx, caller, input.SessionID, input.PartNumber, input.ExpectedSession, input.ExpectedFile)
	if err != nil {
		return nil, fmt.Errorf("fileupload.RenewUploadURL: %w", err)
	}
	response, err := converter.FromRenewUploadURLOutput(value, part, input.PartNumber)
	if err != nil {
		return nil, fmt.Errorf("fileupload.RenewUploadURL response: %w", err)
	}
	return response, nil
}
