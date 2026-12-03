package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
)

// Preferences owns only its aggregate. Cross-aggregate guards, pointer changes and outbox
// must be composed by a use case through TransactionManager, in documented lock order.
type Preferences interface {
	Get(context.Context, uuid.UUID) (*preferences.Preferences, error)
	Create(context.Context, *preferences.Preferences) error
	Update(context.Context, *preferences.Preferences, int64) error
}
