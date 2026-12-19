package events

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/kafka"
	"github.com/krackl1n/careeria/services/notification/internal/domain/source"
)

type mailbox struct {
	Service
	outcome string
}

func (m *mailbox) QuarantineEvent(_ context.Context, _, _ string, _ int32, _ int64, _, reason string) error {
	m.outcome = reason
	return nil
}
func (m *mailbox) IgnoreEvent(context.Context, string, uuid.UUID, string) error {
	m.outcome = "ignored"
	return nil
}
func (m *mailbox) Apply(ctx context.Context, _ source.Receipt, send func(context.Context) error) error {
	return send(ctx)
}
func (m *mailbox) SendVerification(_ context.Context, _ uuid.UUID, address, code string) error {
	m.outcome = address + "/" + code
	return nil
}
func TestVerificationDelivery(t *testing.T) {
	for _, test := range []struct {
		address, code string
		ttl           time.Duration
		expected      string
	}{
		{"user@example.test", "012345", time.Minute, "user@example.test/012345"},
		{"user@example.test", "012345", -time.Minute, "ignored"},
		{"user@example.test", "abcdef", time.Minute, "INVALID_CHALLENGE"},
		{"user@example.test\r\nBcc: other@example.test", "012345", time.Minute, "INVALID_ADDRESS"},
	} {
		m := new(mailbox)
		c := Consumer{service: m, config: Config{ProcessingTimeout: time.Second, MaxMessageBytes: 4096}}
		c.EnableVerification(m, m)
		id := uuid.New()
		payload, err := json.Marshal(map[string]any{"challenge_id": id, "email": test.address, "code": test.code, "expires_at": time.Now().Add(test.ttl)})
		if err != nil {
			t.Fatal(err)
		}
		value, err := json.Marshal(kafka.EventEnvelope{EventID: uuid.New(), EventType: "EmailVerificationChallengeIssued", AggregateID: id, AggregateType: "email_verification_challenge", OccurredAt: time.Now(), Payload: payload})
		if err != nil {
			t.Fatal(err)
		}
		if err = c.Handle(context.Background(), kafka.ConsumedMessage{Topic: "identity.events", Value: value}); err != nil || m.outcome != test.expected {
			t.Fatalf("expected %q, got %q, error %v", test.expected, m.outcome, err)
		}
	}
}
