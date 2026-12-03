package resume

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/file"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
)

type Service interface {
	CancelResumeUpload(ctx context.Context, in dto.CancelUpload) (*resumeversion.Version, error)
	RenameResume(ctx context.Context, in dto.RenameResume) (dto.ResumeResult, error)
	SetPrimaryResume(ctx context.Context, in dto.SetPrimaryResume) (dto.PrimaryResult, error)
	DeleteResume(ctx context.Context, in dto.DeleteResume) (dto.DeleteResult, error)
	ActivateResumeVersion(ctx context.Context, in dto.ActivateVersion) (dto.ResumeResult, error)
	BeginResumeVersionUpload(ctx context.Context, in dto.BeginVersionUpload) (dto.UploadResult, error)
	CompleteResumeUpload(ctx context.Context, in dto.CompleteUpload) (dto.UploadResult, error)
	BeginResumeUpload(ctx context.Context, in dto.BeginResumeUpload) (dto.UploadResult, error)
}

type DownloadService interface {
	GetResumeDownloadURL(context.Context, uuid.UUID, uuid.UUID) (file.Download, error)
}

type Handler struct {
	pb.UnimplementedResumeServiceServer
	service   Service
	downloads DownloadService
}

func NewHandler(service Service, downloads DownloadService) (*Handler, error) {
	if service == nil || downloads == nil {
		return nil, errors.New("resume command and download services are required")
	}

	return &Handler{service: service, downloads: downloads}, nil
}
