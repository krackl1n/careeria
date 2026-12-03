package event

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

type Metadata struct {
	EventID    uuid.UUID `json:"event_id"`
	OccurredAt time.Time `json:"occurred_at"`
}

func (m Metadata) EventMetadata() Metadata { return m }

type Event interface {
	EventMetadata() Metadata
	EventType() string
	AggregateType() string
	AggregateID() uuid.UUID
	AggregateVersion() int64
}

type Factory func(Metadata, uuid.UUID, int64) Event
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

func NewMessage(id uuid.UUID, event Event) (Message, error) {
	metadata := event.EventMetadata()
	if id == uuid.Nil || metadata.EventID == uuid.Nil || metadata.OccurredAt.IsZero() || event.AggregateID() == uuid.Nil || event.AggregateVersion() < 1 {
		return Message{}, errors.New("invalid candidate event metadata")
	}

	payload, err := json.Marshal(event)
	if err != nil {
		return Message{}, err
	}

	return Message{
		ID:               id,
		EventID:          metadata.EventID,
		AggregateID:      event.AggregateID(),
		AggregateType:    event.AggregateType(),
		EventType:        event.EventType(),
		AggregateVersion: event.AggregateVersion(),
		Payload:          payload,
		OccurredAt:       metadata.OccurredAt,
	}, nil
}
