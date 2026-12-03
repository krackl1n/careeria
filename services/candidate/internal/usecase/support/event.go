package support

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/event"
)

func (c Core) Event(ctx context.Context, kind, aggregate string, id uuid.UUID, version int64) error {
	eventID, now := c.IDs.New(), c.Now()
	payload, err := json.Marshal(event.Payload{SchemaVersion: 1, EventID: eventID.String(), AggregateType: aggregate, AggregateID: id.String(), AggregateVersion: version, EventType: kind, OccurredAt: now})
	if err != nil {
		return err
	}
	return c.Outbox.Create(ctx, event.Message{ID: c.IDs.New(), EventID: eventID, AggregateID: id, AggregateType: aggregate, AggregateVersion: version, EventType: kind, Payload: payload, OccurredAt: now})
}
