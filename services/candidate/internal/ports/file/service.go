package file

import (
	"context"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/file"
)

// Service is Candidate's domain port. Its adapter must implement the agreed File
// protocol, stable Begin/Release operation IDs and definitive lookup semantics.
type Service interface {
	Begin(context.Context, domain.UploadRequest) (domain.BeginResult, error)
	Complete(context.Context, uuid.UUID) (domain.Observation, error)
	Lookup(context.Context, uuid.UUID) (domain.Observation, error)
	Release(context.Context, domain.ReleaseRequest) error
	Download(context.Context, domain.DownloadRequest) (domain.Download, error)
}
