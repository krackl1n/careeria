package event

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Metadata struct {
	EventID    uuid.UUID `json:"event_id"`
	OccurredAt time.Time `json:"occurred_at"`
}

type Message struct {
	ID               uuid.UUID
	EventID          uuid.UUID
	AggregateID      uuid.UUID
	AggregateType    string
	EventType        string
	AggregateVersion int64
	Payload          json.RawMessage
	OccurredAt       time.Time
}
