package events

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/kafka"
	"github.com/krackl1n/careeria/services/notification/internal/domain/recipient"
)

type verificationRecorder struct {
	Service
	result string
}

func (r *verificationRecorder) SendVerification(_ context.Context, _ string, _ uuid.UUID, _ string, email recipient.Email, code string, _ time.Time) error {
	r.result = email.Address + "/" + code
	return nil
}

func (r *verificationRecorder) QuarantineEvent(_ context.Context, _, _ string, _ int32, _ int64, _, reason string) error {
	r.result = reason
	return nil
}

func (r *verificationRecorder) IgnoreEvent(context.Context, string, uuid.UUID, string) error {
	r.result = "ignored"
	return nil
}

func TestConsumerHandleVerification(t *testing.T) {
	const address = "person@example.invalid"
	const topic = "identity.events"
	for _, tc := range []struct {
		name    string
		topic   string
		address string
		code    string
		want    string
	}{
		{"preserves leading zero", topic, address, "012345", address + "/012345"},
		{"other topic", "other", address, "123456", "ignored"},
		{"invalid address", topic, "broken", "123456", "INVALID_RECIPIENT"},
		{"invalid code", topic, address, "1234xz", "INVALID_CHALLENGE"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			recorder := new(verificationRecorder)
			consumer := Consumer{service: recorder, config: Config{VerificationTopic: topic, ProcessingTimeout: time.Second, MaxMessageBytes: 4096}}
			payload, err := json.Marshal(map[string]any{"email_id": uuid.New(), "email": tc.address, "code": tc.code, "expires_at": time.Now().Add(time.Minute)})
			if err != nil {
				t.Fatal(err)
			}
			value, err := json.Marshal(kafka.EventEnvelope{EventID: uuid.New(), EventType: "EmailVerificationChallengeIssued", OccurredAt: time.Now(), Payload: payload})
			if err != nil {
				t.Fatal(err)
			}
			if err := consumer.Handle(context.Background(), kafka.ConsumedMessage{Topic: tc.topic, Value: value}); err != nil {
				t.Fatal(err)
			}
			if recorder.result != tc.want {
				t.Fatalf("got %q, want %q", recorder.result, tc.want)
			}
		})
	}
}
