package event

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
)

type Metadata struct {
	EventID    uuid.UUID `json:"event_id"`
	OccurredAt time.Time `json:"occurred_at"`
}

func (m Metadata) EventMetadata() Metadata { return m }

type Event interface {
	EventMetadata() Metadata
	EventType() string
	AggregateID() uuid.UUID
	AggregateVersion() int64
}

type Factory func(Metadata, *domain.Vacancy) Event
type Message struct {
	ID               uuid.UUID
	EventID          uuid.UUID
	AggregateID      uuid.UUID
	AggregateVersion int64
	EventType        string
	Payload          json.RawMessage
	OccurredAt       time.Time
}

func NewMessage(id uuid.UUID, event Event) (Message, error) {
	if event == nil {
		return Message{}, errors.New("vacancy event is required")
	}

	metadata := event.EventMetadata()
	if id == uuid.Nil || metadata.EventID == uuid.Nil || metadata.OccurredAt.IsZero() || event.AggregateID() == uuid.Nil || event.AggregateVersion() < 1 {
		return Message{}, errors.New("invalid vacancy event metadata")
	}

	payload, err := json.Marshal(event)
	if err != nil {
		return Message{}, err
	}

	return Message{
		ID:               id,
		EventID:          metadata.EventID,
		AggregateID:      event.AggregateID(),
		AggregateVersion: event.AggregateVersion(),
		EventType:        event.EventType(),
		Payload:          payload,
		OccurredAt:       metadata.OccurredAt,
	}, nil
}
