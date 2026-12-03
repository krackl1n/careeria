package event

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Message is the persisted integration-event envelope. Payload must use the
// versioned event contract and must not contain profile text, contacts or URLs.
type Message struct {
	ID, EventID, AggregateID uuid.UUID
	AggregateType, EventType string
	AggregateVersion         int64
	Payload                  json.RawMessage
	OccurredAt               time.Time
}

// Payload follows the CandidateEvent protobuf JSON field names without importing
// transport-generated types into the domain or use cases.
type Payload struct {
	SchemaVersion    uint32    `json:"schemaVersion"`
	EventID          string    `json:"eventId"`
	AggregateType    string    `json:"aggregateType"`
	AggregateID      string    `json:"aggregateId"`
	AggregateVersion int64     `json:"aggregateVersion,string"`
	EventType        string    `json:"eventType"`
	OccurredAt       time.Time `json:"occurredAt"`
}
