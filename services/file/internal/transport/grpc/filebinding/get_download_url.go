package filebinding

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/file/internal/transport/grpc/converter"
)

func (h *Handler) GetDownloadURL(ctx context.Context, req *pb.GetDownloadURLRequest) (*pb.GetDownloadURLResponse, error) {
	caller, err := h.callers.Caller(ctx)
	if err != nil {
		return nil, fmt.Errorf("filebinding.GetDownloadURL principal: %w", err)
	}
	input, err := converter.ToGetDownloadURLInput(req)
	if err != nil {
		return nil, fmt.Errorf("filebinding.GetDownloadURL request: %w", err)
	}
	value, err := h.service.GetDownloadURL(ctx, caller, input.FileID, input.BindingID)
	if err != nil {
		return nil, fmt.Errorf("filebinding.GetDownloadURL: %w", err)
	}
	response, err := converter.FromGetDownloadURLOutput(value)
	if err != nil {
		return nil, fmt.Errorf("filebinding.GetDownloadURL response: %w", err)
	}
	return response, nil
}
