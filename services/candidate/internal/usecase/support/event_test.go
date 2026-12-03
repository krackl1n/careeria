package support

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/event"
	"google.golang.org/protobuf/encoding/protojson"
)

type eventIDs struct{}

func (eventIDs) New() uuid.UUID { return uuid.New() }

type eventClock struct{}

func (eventClock) Now() time.Time { return time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC) }

type eventSink struct{ message event.Message }

func (s *eventSink) Create(_ context.Context, m event.Message) error { s.message = m; return nil }
func TestEventPayloadMatchesProtobufContract(t *testing.T) {
	sink := &eventSink{}
	core := Core{IDs: eventIDs{}, Clock: eventClock{}, Outbox: sink}
	id := uuid.New()
	const version int64 = 9007199254740993
	if err := core.Event(context.Background(), "CandidateProfileChanged", "CandidateProfile", id, version); err != nil {
		t.Fatal(err)
	}
	var payload pb.CandidateEvent
	if err := protojson.Unmarshal(sink.message.Payload, &payload); err != nil {
		t.Fatal(err)
	}
	if err := payload.ValidateAll(); err != nil {
		t.Fatal(err)
	}
	if payload.AggregateVersion != version || payload.AggregateId != id.String() || payload.EventId != sink.message.EventID.String() {
		t.Fatal("event payload diverged from persisted envelope")
	}
}
