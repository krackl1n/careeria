package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/file/internal/domain/readmodel"
)

type CompleteUploadInput struct {
	SessionID       uuid.UUID
	ExpectedSession int64
	ExpectedFile    int64
}

func ToCompleteUploadInput(req *pb.CompleteUploadRequest) (CompleteUploadInput, error) {
	var out CompleteUploadInput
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

func FromCompleteUploadOutput(value readmodel.Upload) (*pb.CompleteUploadResponse, error) {
	observation, err := Upload(value)
	if err != nil {
		return nil, err
	}
	return &pb.CompleteUploadResponse{Upload: observation}, nil
}
