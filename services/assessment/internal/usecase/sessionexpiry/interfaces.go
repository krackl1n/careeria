package sessionexpiry

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/session"
)

type TransactionManager interface {
	Do(context.Context, func(context.Context) error) error
}

type Clock interface {
	Now() time.Time
}

type IDGenerator interface {
	New() uuid.UUID
}

type EventEncoder interface {
	Encode(any) ([]byte, error)
}

type OutboxRepository interface {
	CreateMany(context.Context, []uuid.UUID, []uuid.UUID, []uuid.UUID, string, string, []int64, [][]byte, time.Time) error
}

type SessionRepository interface {
	LockExpired(context.Context, time.Time, int) ([]*session.Session, error)
	UpdateMany(context.Context, []*session.Session, []int64) error
}
