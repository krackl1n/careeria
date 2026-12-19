package resume

import (
	"context"
	"errors"

	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	file "github.com/krackl1n/careeria/services/candidate/internal/domain/resumefile"
	upload "github.com/krackl1n/careeria/services/candidate/internal/domain/resumeupload"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	application "github.com/krackl1n/careeria/services/candidate/internal/usecase/resume"
)

type Service interface {
	CancelResumeUpload(ctx context.Context, actorID uuid.UUID, candidateID uuid.UUID, versionID uuid.UUID, expectedVersion int64) (*resumeversion.Version, error)
	RenameResume(
		ctx context.Context,
		actorID uuid.UUID,
		candidateID uuid.UUID,
		expectedProfileVersion int64,
		resumeID uuid.UUID,
		expectedVersion int64,
		title string,
	) (application.ResumeResult, error)
	SetPrimaryResume(
		ctx context.Context,
		actorID uuid.UUID,
		candidateID uuid.UUID,
		expectedProfileVersion int64,
		resumeID *uuid.UUID,
		expectedVersion int64,
		expectedResumeVersion int64,
		expectedDocumentVersion int64,
	) (application.PrimaryResult, error)
	DeleteResume(
		ctx context.Context,
		actorID uuid.UUID,
		candidateID uuid.UUID,
		expectedProfileVersion int64,
		resumeID uuid.UUID,
		expectedVersion int64,
		expectedPreferenceVersion int64,
	) (application.DeleteResult, error)
	ActivateResumeVersion(
		ctx context.Context,
		actorID uuid.UUID,
		candidateID uuid.UUID,
		expectedProfileVersion int64,
		resumeID uuid.UUID,
		versionID uuid.UUID,
		expectedVersion int64,
		expectedDocumentVersion int64,
	) (application.ResumeResult, error)
	BeginResumeVersionUpload(
		ctx context.Context,
		actorID uuid.UUID,
		candidateID uuid.UUID,
		expectedProfileVersion int64,
		resumeID uuid.UUID,
		operationID uuid.UUID,
		expectedVersion int64,
		originalFilename string,
	) (upload.Upload, error)
	CompleteResumeUpload(
		ctx context.Context,
		actorID uuid.UUID,
		candidateID uuid.UUID,
		expectedProfileVersion int64,
		versionID uuid.UUID,
		expectedVersion int64,
	) (upload.Upload, error)
	BeginResumeUpload(
		ctx context.Context,
		actorID uuid.UUID,
		candidateID uuid.UUID,
		expectedProfileVersion int64,
		operationID uuid.UUID,
		title string,
		language string,
		originalFilename string,
	) (upload.Upload, error)
}

type DownloadService interface {
	GetResumeDownloadURL(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) (file.Download, error)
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

	return &Handler{
		service:   service,
		downloads: downloads,
	}, nil
}
