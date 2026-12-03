package candidatequery

import (
	"context"
	"errors"

	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	file "github.com/krackl1n/careeria/services/candidate/internal/file"
	view "github.com/krackl1n/careeria/services/candidate/internal/readmodel"
)

type Service interface {
	GetResume(ctx context.Context, actor, id uuid.UUID) (view.ResumeDocument, error)
	GetMyProfile(ctx context.Context, actor uuid.UUID) (view.OwnProfile, error)
	GetCandidateProfile(ctx context.Context, actor, id uuid.UUID) (view.Document, error)
	GetResumeDownloadURL(ctx context.Context, actor, versionID uuid.UUID) (file.Download, error)
	ListResumeVersions(ctx context.Context, actor, resumeID uuid.UUID, limit int, before *int32) (view.VersionPage, error)
	ListResumes(ctx context.Context, actor, candidate uuid.UUID, limit int, cursor *view.Cursor) (view.ResumePage, error)
	ListDiscoverableCandidates(ctx context.Context, actor uuid.UUID, limit int, cursor *view.Cursor) (view.Page, error)
}

type Handler struct {
	pb.UnimplementedCandidateQueryServiceServer
	service Service
}

func NewHandler(service Service) (*Handler, error) {
	if service == nil {
		return nil, errors.New("candidatequery service is required")
	}

	return &Handler{service: service}, nil
}
