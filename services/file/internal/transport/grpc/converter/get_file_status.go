package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/file/internal/domain/file"
)

type GetFileStatusInput struct {
	FileID    uuid.UUID
	BindingID uuid.UUID
}

func ToGetFileStatusInput(req *pb.GetFileStatusRequest) (GetFileStatusInput, error) {
	var out GetFileStatusInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}
	var err error
	out.FileID, err = requestUUID(req.FileId, "file_id")
	if err != nil {
		return out, err
	}
	out.BindingID, err = requestUUID(req.BindingId, "binding_id")
	if err != nil {
		return out, err
	}
	return out, nil
}

func FromGetFileStatusOutput(value *file.File) (*pb.GetFileStatusResponse, error) {
	f, err := File(value)
	if err != nil {
		return nil, err
	}
	return &pb.GetFileStatusResponse{File: f}, nil
}
