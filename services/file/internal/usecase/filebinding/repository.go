package filebinding

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/file/internal/domain/binding"
	"github.com/krackl1n/careeria/services/file/internal/domain/cleanup"
	"github.com/krackl1n/careeria/services/file/internal/domain/file"
)

type FileRepository interface {
	GetByID(context.Context, uuid.UUID) (*file.File, error)
	Lock(context.Context, uuid.UUID) (*file.File, error)
	Update(context.Context, *file.File, int64) error
}

type BindingRepository interface {
	Create(context.Context, *binding.Binding) error
	GetByID(context.Context, uuid.UUID) (*binding.Binding, error)
	Lock(context.Context, uuid.UUID) (*binding.Binding, error)
	FindBindOperation(context.Context, string, uuid.UUID) (uuid.UUID, error)
	Update(context.Context, *binding.Binding, int64) error
	CountHoldingMany(context.Context, []uuid.UUID) (map[uuid.UUID]int, error)
}

type SessionRepository interface {
	HasOpenMany(context.Context, []uuid.UUID) (map[uuid.UUID]bool, error)
	WriteHorizons(context.Context, []uuid.UUID) (map[uuid.UUID]time.Time, error)
}

type CleanupRepository interface {
	Create(context.Context, *cleanup.Job) error
}
