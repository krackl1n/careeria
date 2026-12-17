package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/file/internal/domain/binding"
	"github.com/krackl1n/careeria/services/file/internal/domain/file"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ResolveBindingReleaseInput struct {
	FileID       uuid.UUID
	BindID       uuid.UUID
	ReleaseID    uuid.UUID
	ResourceType string
	ResourceID   uuid.UUID
}

func ToResolveBindingReleaseInput(req *pb.ResolveBindingReleaseRequest) (ResolveBindingReleaseInput, error) {
	var out ResolveBindingReleaseInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}
	var err error
	out.FileID, err = requestUUID(req.FileId, "file_id")
	if err != nil {
		return out, err
	}
	out.BindID, err = requestUUID(req.BindOperationId, "bind_operation_id")
	if err != nil {
		return out, err
	}
	out.ReleaseID, err = requestUUID(req.ReleaseOperationId, "release_operation_id")
	if err != nil {
		return out, err
	}
	out.ResourceID, err = requestUUID(req.ResourceId, "resource_id")
	out.ResourceType = req.ResourceType
	return out, err
}
func FromResolveBindingReleaseOutput(f *file.File, b *binding.Binding) (*pb.ResolveBindingReleaseResponse, error) {
	value, err := File(f)
	if err != nil {
		return nil, err
	}
	bound, err := Binding(b)
	if err != nil {
		return nil, err
	}
	return &pb.ResolveBindingReleaseResponse{File: value, Binding: bound}, nil
}
