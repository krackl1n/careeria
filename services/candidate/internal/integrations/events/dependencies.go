package events

import (
	"context"
	"time"

	"github.com/google/uuid"
	event "github.com/krackl1n/careeria/services/candidate/internal/domain/event"
)

type IDs interface{ New() uuid.UUID }
type Clock interface{ Now() time.Time }
type Outbox interface {
	Create(context.Context, event.Message) error
}
