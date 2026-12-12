package converter

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	domain "github.com/krackl1n/careeria/services/file/internal/domain/file"
)

func File(value *domain.File) (*pb.StoredFile, error) {
	if value == nil {
		return nil, status.Error(codes.Internal, "missing file resource")
	}
	state, err := FileState(value.State)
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
	ready, err := optionalTime(value.ReadyAt)
	if err != nil {
		return nil, err
	}
	deleted, err := optionalTime(value.DeletedAt)
	if err != nil {
		return nil, err
	}
	var verified *pb.VerifiedFileContent
	if value.Verified != nil {
		verified = &pb.VerifiedFileContent{MimeType: value.Verified.MIMEType, SizeBytes: value.Verified.SizeBytes, Sha256: value.Verified.SHA256}
	}
	return &pb.StoredFile{
		Id:               value.ID.String(),
		OwnerIdentityId:  value.OwnerIdentityID.String(),
		Purpose:          value.Purpose,
		State:            state,
		DeclaredFilename: value.DeclaredFilename,
		Verified:         verified,
		RejectionCode:    value.RejectionCode,
		Version:          value.Version,
		CreatedAt:        created,
		UpdatedAt:        updated,
		ReadyAt:          ready,
		DeletedAt:        deleted,
	}, nil
}
