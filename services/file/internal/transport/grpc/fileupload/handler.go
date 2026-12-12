package fileupload

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/file/internal/domain/access"
	"github.com/krackl1n/careeria/services/file/internal/domain/content"
	"github.com/krackl1n/careeria/services/file/internal/domain/file"
	"github.com/krackl1n/careeria/services/file/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/file/internal/domain/storage"
)

type Service interface {
	BeginUpload(context.Context, access.Caller, uuid.UUID, uuid.UUID, string, string, string, uuid.UUID, content.Declaration) (readmodel.Upload, *storage.SignedURL, error)
	GetUpload(context.Context, access.Caller, uuid.UUID) (readmodel.Upload, error)
	GetUploadOperation(context.Context, access.Caller, uuid.UUID) (readmodel.Upload, error)
	RenewUploadURL(context.Context, access.Caller, uuid.UUID, int32, int64, int64) (readmodel.Upload, storage.SignedURL, error)
	CompleteUpload(context.Context, access.Caller, uuid.UUID, int64, int64) (readmodel.Upload, error)
	CancelUpload(context.Context, access.Caller, uuid.UUID, int64, int64) (readmodel.Upload, error)
	GetFileStatus(context.Context, access.Caller, uuid.UUID, uuid.UUID) (*file.File, error)
}

type CallerResolver interface {
	Caller(context.Context) (access.Caller, error)
}

type Handler struct {
	pb.UnimplementedFileUploadServiceServer
	service Service
	callers CallerResolver
}

func NewHandler(service Service, callers CallerResolver) (*Handler, error) {
	if service == nil {
		return nil, fmt.Errorf("file upload service is required")
	}
	if callers == nil {
		return nil, fmt.Errorf("file service caller resolver is required")
	}
	return &Handler{service: service, callers: callers}, nil
}
