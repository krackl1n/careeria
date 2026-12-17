package fileretention

import (
	"context"
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/admin/v1"
	"github.com/krackl1n/careeria/services/file/internal/transport/grpc/converter"
)

func (h *Handler) ResolveRetainedFiles(ctx context.Context, req *pb.ResolveRetainedFilesRequest) (*pb.ResolveRetainedFilesResponse, error) {
	caller, err := h.callers.Caller(ctx)
	if err != nil {
		return nil, fmt.Errorf("ResolveRetainedFiles caller: %w", err)
	}

	resourceID, ids, err := converter.RetentionIDs(req)
	if err != nil {
		return nil, fmt.Errorf("ResolveRetainedFiles input: %w", err)
	}

	files, err := h.service.ResolveRetainedFiles(ctx, caller, req.ResourceType, resourceID, req.Purpose, ids)
	if err != nil {
		return nil, fmt.Errorf("ResolveRetainedFiles: %w", err)
	}
	return converter.RetainedFiles(files), nil
}
