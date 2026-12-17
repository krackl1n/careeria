package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/file/internal/domain/binding"
)

type ReleaseBindingInput struct {
	FileID          uuid.UUID
	BindingID       uuid.UUID
	OperationID     uuid.UUID
	ExpectedFile    int64
	ExpectedBinding int64
}

func ToReleaseBindingInput(req *pb.ReleaseBindingRequest) (ReleaseBindingInput, error) {
	var out ReleaseBindingInput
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
	out.OperationID, err = requestUUID(req.OperationId, "operation_id")
	if err != nil {
		return out, err
	}
	out.ExpectedFile = req.ExpectedFileVersion
	out.ExpectedBinding = req.ExpectedBindingVersion
	return out, nil
}

func FromReleaseBindingOutput(value *binding.Binding, version int64) (*pb.ReleaseBindingResponse, error) {
	b, err := Binding(value)
	if err != nil {
		return nil, err
	}
	return &pb.ReleaseBindingResponse{Binding: b, FileVersion: version}, nil
}
