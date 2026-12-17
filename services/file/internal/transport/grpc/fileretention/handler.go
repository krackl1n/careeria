package fileretention

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/admin/v1"
	"github.com/krackl1n/careeria/services/file/internal/domain/access"
	"github.com/krackl1n/careeria/services/file/internal/domain/readmodel"
)

type Service interface {
	ResolveRetainedFiles(context.Context, access.Caller, string, uuid.UUID, string, []uuid.UUID) ([]readmodel.RetainedFile, error)
}

type CallerResolver interface {
	Caller(context.Context) (access.Caller, error)
}

type Handler struct {
	pb.UnimplementedFileRetentionServiceServer
	service Service
	callers CallerResolver
}

func NewHandler(service Service, callers CallerResolver) (*Handler, error) {
	if service == nil || callers == nil {
		return nil, fmt.Errorf("file retention service and caller resolver are required")
	}
	return &Handler{service: service, callers: callers}, nil
}
