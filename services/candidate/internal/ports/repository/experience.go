package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
)

// Experience owns only its aggregate. Cross-aggregate guards, pointer changes and outbox
// must be composed by a use case through TransactionManager, in documented lock order.
type Experience interface {
	Get(context.Context, uuid.UUID) (*experience.Experience, error)
	Create(context.Context, *experience.Experience, uuid.UUID, string) error
	Update(context.Context, *experience.Experience, int64) error
	GetByCreateRequest(context.Context, uuid.UUID) (*experience.Experience, string, error)
	Delete(context.Context, uuid.UUID, uuid.UUID, int64) error
}
