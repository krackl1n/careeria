package converter

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	domain "github.com/krackl1n/careeria/services/file/internal/domain/uploadsession"
)

var uploadsessionStates = map[domain.State]pb.FileUploadState{
	domain.Initializing: pb.FileUploadState_FILE_UPLOAD_STATE_INITIALIZING,
	domain.Uploading:    pb.FileUploadState_FILE_UPLOAD_STATE_UPLOADING,
	domain.Completing:   pb.FileUploadState_FILE_UPLOAD_STATE_COMPLETING,
	domain.Completed:    pb.FileUploadState_FILE_UPLOAD_STATE_COMPLETED,
	domain.Cancelled:    pb.FileUploadState_FILE_UPLOAD_STATE_CANCELLED,
	domain.Expired:      pb.FileUploadState_FILE_UPLOAD_STATE_EXPIRED,
}

func UploadState(value domain.State) (pb.FileUploadState, error) {
	out, ok := uploadsessionStates[value]
	if !ok {
		return 0, status.Error(codes.Internal, "invalid uploadsession resource state")
	}
	return out, nil
}
