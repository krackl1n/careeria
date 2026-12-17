package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/file/internal/domain/readmodel"
)

type CancelUploadInput struct {
	SessionID       uuid.UUID
	ExpectedSession int64
	ExpectedFile    int64
}

func ToCancelUploadInput(req *pb.CancelUploadRequest) (CancelUploadInput, error) {
	var out CancelUploadInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}
	var err error
	out.SessionID, err = requestUUID(req.UploadSessionId, "upload_session_id")
	if err != nil {
		return out, err
	}
	out.ExpectedSession = req.ExpectedSessionVersion
	out.ExpectedFile = req.ExpectedFileVersion
	return out, nil
}

func FromCancelUploadOutput(value readmodel.Upload) (*pb.CancelUploadResponse, error) {
	observation, err := Upload(value)
	if err != nil {
		return nil, err
	}
	return &pb.CancelUploadResponse{Upload: observation}, nil
}
