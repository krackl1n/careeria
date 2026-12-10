package events

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	event "github.com/krackl1n/careeria/services/hiring/internal/domain/event"
)

type IDGenerator interface{ New() uuid.UUID }
type Factory struct{ ids IDGenerator }

func NewFactory(ids IDGenerator) Factory { return Factory{ids: ids} }
func (f Factory) Create(
	eventType event.Type,
	aggregateType event.AggregateType,
	aggregateID uuid.UUID,
	aggregateVersion *int64,
	payload any,
	occurredAt time.Time,
) (event.Message, error) {
	if eventType == "" {
		return event.Message{}, fmt.Errorf("event type is required")
	}
	if aggregateType == "" {
		return event.Message{}, fmt.Errorf("aggregate type is required")
	}
	if aggregateID == uuid.Nil {
		return event.Message{}, fmt.Errorf("aggregate ID is required")
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return event.Message{}, fmt.Errorf("marshal event payload: %w", err)
	}

	eventID := uuid.New()
	if f.ids != nil {
		eventID = f.ids.New()
	}

	partitionKey := aggregateID.String()

	return event.Message{
		ID:               eventID,
		EventID:          eventID,
		AggregateType:    aggregateType,
		AggregateID:      aggregateID,
		AggregateVersion: aggregateVersion,
		EventType:        eventType,
		Payload:          payloadBytes,
		Headers: map[string]any{
			"aggregate_type": string(aggregateType),
			"event_type":     string(eventType),
		},
		PartitionKey: &partitionKey,
		OccurredAt:   occurredAt,
	}, nil
}
