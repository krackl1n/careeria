package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

// ResumeVersion owns only its aggregate. Cross-aggregate guards, pointer changes and outbox
// must be composed by a use case through TransactionManager, in documented lock order.
type ResumeVersion interface {
	Get(context.Context, uuid.UUID) (*resumeversion.Version, error)
	Create(context.Context, *resumeversion.Version) error
	Update(context.Context, *resumeversion.Version, int64) error
	GetByOperation(context.Context, uuid.UUID) (*resumeversion.Version, error)
	FindUnfinished(context.Context, time.Time, int) ([]*resumeversion.Version, error)
}
