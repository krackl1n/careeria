package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/file/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/file/internal/domain/storage"
)

type RenewUploadURLInput struct {
	SessionID       uuid.UUID
	PartNumber      int32
	ExpectedSession int64
	ExpectedFile    int64
}

func ToRenewUploadURLInput(req *pb.RenewUploadURLRequest) (RenewUploadURLInput, error) {
	var out RenewUploadURLInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}
	var err error
	out.SessionID, err = requestUUID(req.UploadSessionId, "upload_session_id")
	if err != nil {
		return out, err
	}
	out.PartNumber = req.PartNumber
	out.ExpectedSession = req.ExpectedSessionVersion
	out.ExpectedFile = req.ExpectedFileVersion
	return out, nil
}

func FromRenewUploadURLOutput(value readmodel.Upload, signed storage.SignedURL, partNumber int32) (*pb.RenewUploadURLResponse, error) {
	observation, err := Upload(value)
	if err != nil {
		return nil, err
	}
	part, err := UploadPart(signed, partNumber)
	if err != nil {
		return nil, err
	}
	return &pb.RenewUploadURLResponse{Upload: observation, Part: part}, nil
}
