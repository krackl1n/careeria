package repository

import (
	"context"

	"github.com/google/uuid"
	view "github.com/krackl1n/careeria/services/candidate/internal/domain/candidateview"
)

// ProfileReader supplies projections, not aggregates. The caller verifies the
// authenticated actor, ownership and per-resource access before exposing results.
type ProfileReader interface {
	GetOwn(context.Context, uuid.UUID) (view.OwnProfile, error)
	GetDiscoverable(context.Context, uuid.UUID) (view.Document, error)
	ScanDiscoverable(context.Context, int, *view.Cursor) (view.Page, error)
	ListResumes(context.Context, uuid.UUID, bool, int, *view.Cursor) (view.ResumePage, error)
	ListVersions(context.Context, uuid.UUID, int, *int32) (view.VersionPage, error)
}
