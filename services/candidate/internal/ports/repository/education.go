package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/education"
)

// Education owns only its aggregate. Cross-aggregate guards, pointer changes and outbox
// must be composed by a use case through TransactionManager, in documented lock order.
type Education interface {
	Get(context.Context, uuid.UUID) (*education.Education, error)
	Create(context.Context, *education.Education, uuid.UUID, string) error
	Update(context.Context, *education.Education, int64) error
	GetByCreateRequest(context.Context, uuid.UUID) (*education.Education, string, error)
	Delete(context.Context, uuid.UUID, uuid.UUID, int64) error
}
