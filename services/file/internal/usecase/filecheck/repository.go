package filecheck

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/file/internal/domain/binding"
	"github.com/krackl1n/careeria/services/file/internal/domain/check"
	"github.com/krackl1n/careeria/services/file/internal/domain/file"
	"github.com/krackl1n/careeria/services/file/internal/domain/uploadsession"
)

type FileRepository interface {
	GetByID(context.Context, uuid.UUID) (*file.File, error)
	Lock(context.Context, uuid.UUID) (*file.File, error)
	Update(context.Context, *file.File, int64) error
}

type CheckRepository interface {
	CreateMany(context.Context, []*check.Check) error
	UpdateMany(context.Context, []*check.Check, []check.Status) error
	ListLatest(context.Context, uuid.UUID, string) ([]*check.Check, error)
}

type BindingRepository interface {
	Lock(context.Context, uuid.UUID) (*binding.Binding, error)
	Update(context.Context, *binding.Binding, int64) error
}

type SessionRepository interface {
	ListChecking(context.Context, time.Time, int) ([]uuid.UUID, error)
	Lock(context.Context, uuid.UUID) (*uploadsession.Session, error)
	GetByID(context.Context, uuid.UUID) (*uploadsession.Session, error)
}
