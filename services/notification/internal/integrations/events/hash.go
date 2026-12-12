package events

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/kafka"
)

func eventHash(envelope kafka.EventEnvelope) (string, error) {
	var payload any
	decoder := json.NewDecoder(bytes.NewReader(envelope.Payload))
	decoder.UseNumber()
	if err := decoder.Decode(&payload); err != nil {
		return "", fmt.Errorf("invalid event payload")
	}
	value := struct {
		EventID          uuid.UUID `json:"event_id"`
		EventType        string    `json:"event_type"`
		AggregateType    string    `json:"aggregate_type"`
		AggregateID      uuid.UUID `json:"aggregate_id"`
		AggregateVersion *int64    `json:"aggregate_version"`
		OccurredAt       time.Time `json:"occurred_at"`
		Payload          any       `json:"payload"`
	}{
		EventID:          envelope.EventID,
		EventType:        envelope.EventType,
		AggregateType:    envelope.AggregateType,
		AggregateID:      envelope.AggregateID,
		AggregateVersion: envelope.AggregateVersion,
		OccurredAt:       envelope.OccurredAt.UTC(),
		Payload:          payload,
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return "", fmt.Errorf("encode event fingerprint: %w", err)
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}
