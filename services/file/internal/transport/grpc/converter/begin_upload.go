package converter

import (
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/file/internal/domain/content"
	"github.com/krackl1n/careeria/services/file/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/file/internal/domain/storage"
)

type BeginUploadInput struct {
	OperationID     uuid.UUID
	OwnerIdentityID uuid.UUID
	Purpose         string
	Filename        string
	ResourceType    string
	ResourceID      uuid.UUID
	Declared        content.Declaration
}

func ToBeginUploadInput(req *pb.BeginUploadRequest) (BeginUploadInput, error) {
	var out BeginUploadInput
	if req == nil {
		return out, status.Error(codes.InvalidArgument, "request is required")
	}
	var err error
	out.OperationID, err = requestUUID(req.OperationId, "operation_id")
	if err != nil {
		return out, err
	}
	out.OwnerIdentityID, err = requestUUID(req.OwnerIdentityId, "owner_identity_id")
	if err != nil {
		return out, err
	}
	out.Purpose = req.Purpose
	out.Filename = req.DeclaredFilename
	out.ResourceType = req.ResourceType
	out.ResourceID, err = requestUUID(req.ResourceId, "resource_id")
	if err != nil {
		return out, err
	}
	out.Declared.MIMEType = req.GetDeclaredMimeType()
	out.Declared.SHA256 = req.GetDeclaredSha256()
	if req.DeclaredSizeBytes != nil {
		size := *req.DeclaredSizeBytes
		out.Declared.SizeBytes = &size
	}
	return out, nil
}

func FromBeginUploadOutput(value readmodel.Upload, first *storage.SignedURL) (*pb.BeginUploadResponse, error) {
	observation, err := Upload(value)
	if err != nil {
		return nil, err
	}
	var part *pb.FileUploadPartURL
	if first != nil {
		part, err = UploadPart(*first, 1)
		if err != nil {
			return nil, err
		}
	}
	return &pb.BeginUploadResponse{Upload: observation, FirstPart: part}, nil
}
