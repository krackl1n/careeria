package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
)

// Profile owns only its aggregate. Cross-aggregate guards, pointer changes and outbox
// must be composed by a use case through TransactionManager, in documented lock order.
type Profile interface {
	Lock(context.Context, uuid.UUID) (*profile.Profile, error)
	Get(context.Context, uuid.UUID) (*profile.Profile, error)
	Create(context.Context, *profile.Profile, uuid.UUID, string) error
	Update(context.Context, *profile.Profile, int64) error
	GetByCreateRequest(context.Context, uuid.UUID) (*profile.Profile, string, error)
	GetByIdentity(context.Context, uuid.UUID) (*profile.Profile, error)
	GuardActive(context.Context, uuid.UUID, uuid.UUID, int64, time.Time) (int64, error)
}
