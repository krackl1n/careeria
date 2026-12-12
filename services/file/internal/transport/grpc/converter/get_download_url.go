package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/file/internal/domain/storage"
)

type GetDownloadURLInput struct {
	FileID    uuid.UUID
	BindingID uuid.UUID
}

func ToGetDownloadURLInput(req *pb.GetDownloadURLRequest) (GetDownloadURLInput, error) {
	var out GetDownloadURLInput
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

func FromGetDownloadURLOutput(value storage.SignedURL) (*pb.GetDownloadURLResponse, error) {
	expires, err := responseTime(value.ExpiresAt)
	if err != nil {
		return nil, err
	}
	if err := responseURL(value.URL); err != nil {
		return nil, err
	}
	return &pb.GetDownloadURLResponse{Url: value.URL, ExpiresAt: expires}, nil
}
