package fileupload

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/file/internal/domain/binding"
	"github.com/krackl1n/careeria/services/file/internal/domain/cleanup"
	"github.com/krackl1n/careeria/services/file/internal/domain/file"
	"github.com/krackl1n/careeria/services/file/internal/domain/uploadsession"
)

type FileRepository interface {
	Create(context.Context, *file.File) error
	GetByID(context.Context, uuid.UUID) (*file.File, error)
	Lock(context.Context, uuid.UUID) (*file.File, error)
	Update(context.Context, *file.File, int64) error
}

type SessionRepository interface {
	WriteHorizons(context.Context, []uuid.UUID) (map[uuid.UUID]time.Time, error)
	HasOpenMany(context.Context, []uuid.UUID) (map[uuid.UUID]bool, error)
	Create(context.Context, *uploadsession.Session) error
	GetByID(context.Context, uuid.UUID) (*uploadsession.Session, error)
	Lock(context.Context, uuid.UUID) (*uploadsession.Session, error)
	FindBeginOperation(context.Context, string, uuid.UUID) (uuid.UUID, error)
	Update(context.Context, *uploadsession.Session, int64) error
}

type BindingRepository interface {
	Create(context.Context, *binding.Binding) error
	GetByID(context.Context, uuid.UUID) (*binding.Binding, error)
	Lock(context.Context, uuid.UUID) (*binding.Binding, error)
	Update(context.Context, *binding.Binding, int64) error
	CountHoldingMany(context.Context, []uuid.UUID) (map[uuid.UUID]int, error)
}

type CleanupRepository interface {
	Create(context.Context, *cleanup.Job) error
}
