package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
)

// Resume owns only its aggregate. Cross-aggregate guards, pointer changes and outbox
// must be composed by a use case through TransactionManager, in documented lock order.
type Resume interface {
	Get(context.Context, uuid.UUID) (*resume.Resume, error)
	Create(context.Context, *resume.Resume, uuid.UUID, string) error
	Update(context.Context, *resume.Resume, int64) error
	GetByCreateRequest(context.Context, uuid.UUID) (*resume.Resume, string, error)
	LastOrdinal(context.Context, uuid.UUID) (int32, error)
}
