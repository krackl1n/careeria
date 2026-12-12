package filecleanup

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
	GetMany(context.Context, []uuid.UUID) ([]*file.File, error)
	LockMany(context.Context, []uuid.UUID) ([]*file.File, error)
	UpdateMany(context.Context, []*file.File, []int64) error
}

type SessionRepository interface {
	ListExpired(context.Context, time.Time, int) ([]*uploadsession.Session, error)
	ListReconcile(context.Context, time.Time, int) ([]*uploadsession.Session, error)
	LockMany(context.Context, []uuid.UUID) ([]*uploadsession.Session, error)
	UpdateMany(context.Context, []*uploadsession.Session, []int64) error
	WriteHorizons(context.Context, []uuid.UUID) (map[uuid.UUID]time.Time, error)
	HasOpenMany(context.Context, []uuid.UUID) (map[uuid.UUID]bool, error)
}

type BindingRepository interface {
	LockMany(context.Context, []uuid.UUID) ([]*binding.Binding, error)
	UpdateMany(context.Context, []*binding.Binding, []int64) error
	CountHoldingMany(context.Context, []uuid.UUID) (map[uuid.UUID]int, error)
}

type CleanupRepository interface {
	CreateMany(context.Context, []*cleanup.Job) error
	LockDue(context.Context, time.Time, int) ([]*cleanup.Job, error)
	LockExpired(context.Context, time.Time, int) ([]*cleanup.Job, error)
	SaveClaims(context.Context, []*cleanup.Job) error
	SaveExpired(context.Context, []*cleanup.Job) error
	SaveResults(context.Context, []*cleanup.Job, []int64, []uuid.UUID) error
}
