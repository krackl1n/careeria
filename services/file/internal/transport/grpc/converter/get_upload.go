package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/file/internal/domain/readmodel"
)

type GetUploadInput struct {
	SessionID uuid.UUID
}

func ToGetUploadInput(req *pb.GetUploadRequest) (GetUploadInput, error) {
	var out GetUploadInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}
	var err error
	out.SessionID, err = requestUUID(req.UploadSessionId, "upload_session_id")
	if err != nil {
		return out, err
	}
	return out, nil
}

func FromGetUploadOutput(value readmodel.Upload) (*pb.GetUploadResponse, error) {
	observation, err := Upload(value)
	if err != nil {
		return nil, err
	}
	return &pb.GetUploadResponse{Upload: observation}, nil
}
