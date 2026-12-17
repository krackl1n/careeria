package repository_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/kafka"
	"github.com/krackl1n/careeria/services/notification/internal/integrations/events"
)

func TestConsumerHandle(t *testing.T) {
	for _, tt := range []struct {
		name           string
		unknown        bool
		invalid        bool
		changed        bool
		wantJobs       int
		wantReceipts   int
		wantQuarantine int
	}{
		{name: "redelivery", wantJobs: 2, wantReceipts: 1},
		{name: "unknown", unknown: true, wantReceipts: 1},
		{name: "invalid", invalid: true, wantQuarantine: 1},
		{name: "conflicting source", changed: true, wantJobs: 2, wantReceipts: 1, wantQuarantine: 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			handler, err := events.New(
				f.service,
				events.Config{
					Enabled: true,
					Consumer: kafka.ConsumerConfig{
						Connection: kafka.ConnectionConfig{Brokers: []string{"unused:9092"}, ClientID: "notification-test", Version: "3.6.0"},
						GroupID:    "notification-test",
						Topics:     []string{"business"},
					},
					MaxMessageBytes:   1 << 20,
					MaxRecipients:     10,
					ProcessingTimeout: time.Second,
					Routes: []events.Route{{
						Topic:          "business",
						EventType:      "Notice",
						Revisions:      []string{ruRevision.String()},
						RecipientField: "recipients",
						Parameters:     map[string]string{"message": "message"},
					}},
				},
				false,
			)
			if err != nil {
				t.Fatal(err)
			}
			payload, err := json.Marshal(map[string]any{"recipients": []string{f.recipient.String(), uuid.NewString()}, "message": "hello"})
			if err != nil {
				t.Fatal(err)
			}
			envelope := kafka.EventEnvelope{EventID: uuid.New(), MessageID: uuid.New(), EventType: "Notice", OccurredAt: f.clock.Now(), Payload: payload}
			if tt.unknown {
				envelope.EventType = "Unmapped"
			}
			raw, err := json.Marshal(envelope)
			if err != nil {
				t.Fatal(err)
			}
			if tt.invalid {
				raw = []byte("invalid")
			}
			message := kafka.ConsumedMessage{Topic: "business", Partition: 0, Offset: 1, Value: raw}
			if err := handler.Handle(t.Context(), message); err != nil {
				t.Fatal(err)
			}
			if !tt.invalid {
				envelope.MessageID = uuid.New()
				message.Value, err = json.Marshal(envelope)
				if err != nil {
					t.Fatal(err)
				}
			}
			if tt.changed {
				envelope.Payload = json.RawMessage(`{"recipients":["` + f.recipient.String() + `"],"message":"different"}`)
				message.Value, err = json.Marshal(envelope)
				if err != nil {
					t.Fatal(err)
				}
				message.Offset++
			}
			if err := handler.Handle(t.Context(), message); err != nil {
				t.Fatal(err)
			}
			if count(t, f, "delivery_jobs") != tt.wantJobs || count(t, f, "processed_events") != tt.wantReceipts || count(t, f, "notification_quarantine") != tt.wantQuarantine {
				t.Fatal("unexpected event outcome")
			}
		})
	}
}
