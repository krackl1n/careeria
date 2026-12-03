package service

import (
	"context"

	"github.com/google/uuid"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/candidateview"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/file"
)

type CandidateQuery interface {
	GetResume(ctx context.Context, actor, id uuid.UUID) (view.ResumeDocument, error)
	GetMyProfile(ctx context.Context, actor uuid.UUID) (view.OwnProfile, error)
	GetCandidateProfile(ctx context.Context, actor, id uuid.UUID) (view.Document, error)
	GetResumeDownloadURL(ctx context.Context, actor, versionID uuid.UUID) (file.Download, error)
	ListResumeVersions(ctx context.Context, actor, resumeID uuid.UUID, limit int, before *int32) (view.VersionPage, error)
	ListResumes(ctx context.Context, actor, candidate uuid.UUID, limit int, cursor *view.Cursor) (view.ResumePage, error)
	ListDiscoverableCandidates(ctx context.Context, actor uuid.UUID, limit int, cursor *view.Cursor) (view.Page, error)
}
