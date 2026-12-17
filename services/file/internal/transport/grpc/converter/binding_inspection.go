package converter

import (
	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/file/internal/domain/binding"
	"github.com/krackl1n/careeria/services/file/internal/domain/file"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type BindingInspectionInput struct {
	FileID       uuid.UUID
	ResourceType string
	ResourceID   uuid.UUID
}

func ToBindingInspectionInput(req *pb.InspectFileForBindingRequest) (BindingInspectionInput, error) {
	var out BindingInspectionInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}
	var err error
	out.FileID, err = requestUUID(req.FileId, "file_id")
	if err != nil {
		return out, err
	}
	out.ResourceID, err = requestUUID(req.ResourceId, "resource_id")
	out.ResourceType = req.ResourceType
	return out, err
}
func FromBindingInspectionOutput(f *file.File) (*pb.InspectFileForBindingResponse, error) {
	value, err := File(f)
	if err != nil {
		return nil, err
	}
	return &pb.InspectFileForBindingResponse{File: value}, nil
}

type GetFileBindingInput struct {
	FileID    uuid.UUID
	BindingID uuid.UUID
}

func ToGetFileBindingInput(req *pb.GetFileBindingRequest) (GetFileBindingInput, error) {
	var out GetFileBindingInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}
	var err error
	out.FileID, err = requestUUID(req.FileId, "file_id")
	if err != nil {
		return out, err
	}
	out.BindingID, err = requestUUID(req.BindingId, "binding_id")
	return out, err
}
func FromGetFileBindingOutput(f *file.File, b *binding.Binding) (*pb.GetFileBindingResponse, error) {
	value, err := File(f)
	if err != nil {
		return nil, err
	}
	bound, err := Binding(b)
	if err != nil {
		return nil, err
	}
	return &pb.GetFileBindingResponse{File: value, Binding: bound}, nil
}
