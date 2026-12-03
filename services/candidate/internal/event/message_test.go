package event

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestTypedEventPreservesMetadataAndVersion(t *testing.T) {
	const version int64 = 9007199254740993
	original := CandidateSkillsChanged{
		Metadata: Metadata{
			EventID:    uuid.New(),
			OccurredAt: time.Now().UTC(),
		},
		CandidateID: uuid.New(),
		Version:     version,
	}
	message, err := NewMessage(uuid.New(), original)
	if err != nil {
		t.Fatal(err)
	}

	var decoded CandidateSkillsChanged
	if err := json.Unmarshal(message.Payload, &decoded); err != nil {
		t.Fatal(err)
	}

	if decoded.Version != version || decoded.CandidateID != message.AggregateID || decoded.EventID != message.EventID || message.EventType != "CandidateSkillsChanged" {
		t.Fatal("event data diverged from its outbox envelope")
	}
}
