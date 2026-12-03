package repository

import (
	"context"

	"github.com/krackl1n/careeria/services/candidate/internal/domain/event"
)

// Outbox writes in the same transaction as the aggregate. Delivery is a separate concern.
type Outbox interface {
	Create(context.Context, event.Message) error
}
