package event

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Type string
type AggregateType string

type Message struct {
	ID      uuid.UUID
	EventID uuid.UUID

	AggregateType    AggregateType
	AggregateID      uuid.UUID
	AggregateVersion *int64

	EventType Type
	Payload   json.RawMessage

	Headers      map[string]any
	PartitionKey *string

	OccurredAt time.Time
}
