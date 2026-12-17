package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/file/internal/domain/binding"
)

type BindFileInput struct {
	FileID       uuid.UUID
	OperationID  uuid.UUID
	ExpectedFile int64
	ResourceType string
	ResourceID   uuid.UUID
}

func ToBindFileInput(req *pb.BindFileRequest) (BindFileInput, error) {
	var out BindFileInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}
	var err error
	out.FileID, err = requestUUID(req.FileId, "file_id")
	if err != nil {
		return out, err
	}
	out.OperationID, err = requestUUID(req.OperationId, "operation_id")
	if err != nil {
		return out, err
	}
	out.ExpectedFile = req.ExpectedFileVersion
	out.ResourceType = req.ResourceType
	out.ResourceID, err = requestUUID(req.ResourceId, "resource_id")
	if err != nil {
		return out, err
	}
	return out, nil
}

func FromBindFileOutput(value *binding.Binding, version int64) (*pb.BindFileResponse, error) {
	b, err := Binding(value)
	if err != nil {
		return nil, err
	}
	return &pb.BindFileResponse{Binding: b, FileVersion: version}, nil
}
