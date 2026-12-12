package converter

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	domain "github.com/krackl1n/careeria/services/file/internal/domain/uploadsession"
)

func Session(value *domain.Session) (*pb.FileUploadSession, error) {
	if value == nil {
		return nil, status.Error(codes.Internal, "missing upload session")
	}
	state, err := UploadState(value.State)
	if err != nil {
		return nil, err
	}
	created, err := responseTime(value.CreatedAt)
	if err != nil {
		return nil, err
	}
	updated, err := responseTime(value.UpdatedAt)
	if err != nil {
		return nil, err
	}
	expires, err := responseTime(value.ExpiresAt)
	if err != nil {
		return nil, err
	}
	lastGrant, err := optionalTime(value.LastUploadURLExpiresAt)
	if err != nil {
		return nil, err
	}
	return &pb.FileUploadSession{
		Id:                     value.ID.String(),
		FileId:                 value.FileID.String(),
		BeginOperationId:       value.BeginOperationID.String(),
		State:                  state,
		ExpiresAt:              expires,
		LastUploadUrlExpiresAt: lastGrant,
		Version:                value.Version,
		CreatedAt:              created,
		UpdatedAt:              updated,
	}, nil
}
