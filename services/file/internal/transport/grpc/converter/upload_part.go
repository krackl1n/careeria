package converter

import (
	"net/http"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/file/internal/domain/storage"
)

func UploadPart(value storage.SignedURL, partNumber int32) (*pb.FileUploadPartURL, error) {
	if partNumber < 1 {
		return nil, status.Error(codes.Internal, "invalid signed part number")
	}
	if err := responseURL(value.URL); err != nil {
		return nil, err
	}
	expires, err := responseTime(value.ExpiresAt)
	if err != nil {
		return nil, err
	}
	return &pb.FileUploadPartURL{PartNumber: partNumber, Url: value.URL, Method: http.MethodPut, ExpiresAt: expires}, nil
}
