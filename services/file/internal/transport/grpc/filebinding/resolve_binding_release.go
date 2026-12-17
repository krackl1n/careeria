package filebinding

import (
	"context"
	"fmt"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/file/internal/transport/grpc/converter"
)

func (h *Handler) ResolveBindingRelease(ctx context.Context, req *pb.ResolveBindingReleaseRequest) (*pb.ResolveBindingReleaseResponse, error) {
	caller, err := h.callers.Caller(ctx)
	if err != nil {
		return nil, fmt.Errorf("ResolveBindingRelease caller: %w", err)
	}
	in, err := converter.ToResolveBindingReleaseInput(req)
	if err != nil {
		return nil, fmt.Errorf("ResolveBindingRelease input: %w", err)
	}
	f, b, err := h.service.ResolveBindingRelease(ctx, caller, in.FileID, in.BindID, in.ReleaseID, in.ResourceType, in.ResourceID)
	if err != nil {
		return nil, fmt.Errorf("ResolveBindingRelease: %w", err)
	}
	return converter.FromResolveBindingReleaseOutput(f, b)
}
