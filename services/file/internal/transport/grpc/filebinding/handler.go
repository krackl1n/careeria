package filebinding

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/file/internal/domain/access"
	"github.com/krackl1n/careeria/services/file/internal/domain/binding"
	"github.com/krackl1n/careeria/services/file/internal/domain/storage"
)

type Service interface {
	BindFile(context.Context, access.Caller, uuid.UUID, uuid.UUID, int64, string, uuid.UUID) (*binding.Binding, int64, error)
	ReleaseBinding(context.Context, access.Caller, uuid.UUID, uuid.UUID, uuid.UUID, int64, int64) (*binding.Binding, int64, error)
	GetDownloadURL(context.Context, access.Caller, uuid.UUID, uuid.UUID) (storage.SignedURL, error)
}

type CallerResolver interface {
	Caller(context.Context) (access.Caller, error)
}

type Handler struct {
	pb.UnimplementedFileBindingServiceServer
	service Service
	callers CallerResolver
}

func NewHandler(service Service, callers CallerResolver) (*Handler, error) {
	if service == nil {
		return nil, fmt.Errorf("file binding service is required")
	}
	if callers == nil {
		return nil, fmt.Errorf("file service caller resolver is required")
	}
	return &Handler{service: service, callers: callers}, nil
}
