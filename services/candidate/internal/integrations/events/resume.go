package events

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	events "github.com/krackl1n/careeria/services/candidate/internal/domain/event"
)

func (s *ResumeRecorder) Publish(ctx context.Context, kind string, id uuid.UUID, version int64) error {
	metadata := events.Metadata{
		EventID:    s.ids.New(),
		OccurredAt: s.clock.Now().UTC().Truncate(time.Microsecond),
	}
	var payload any
	var aggregateType string
	switch kind {
	case "ResumeVersionChanged":
		aggregateType = "ResumeVersion"
		payload = events.ResumeVersionChanged{
			EventID:         metadata.EventID,
			OccurredAt:      metadata.OccurredAt,
			ResumeVersionID: id,
			Version:         version,
		}
	case "ResumeVersionReady":
		aggregateType = "ResumeVersion"
		payload = events.ResumeVersionReady{
			EventID:         metadata.EventID,
			OccurredAt:      metadata.OccurredAt,
			ResumeVersionID: id,
			Version:         version,
		}
	case "ResumeVersionExpired":
		aggregateType = "ResumeVersion"
		payload = events.ResumeVersionExpired{
			EventID:         metadata.EventID,
			OccurredAt:      metadata.OccurredAt,
			ResumeVersionID: id,
			Version:         version,
		}
	case "PrimaryResumeChanged":
		aggregateType = "CandidateResumePreference"
		payload = events.PrimaryResumeChanged{
			EventID:     metadata.EventID,
			OccurredAt:  metadata.OccurredAt,
			CandidateID: id,
			Version:     version,
		}
	case "ResumeVersionCancelled":
		aggregateType = "ResumeVersion"
		payload = events.ResumeVersionCancelled{
			EventID:         metadata.EventID,
			OccurredAt:      metadata.OccurredAt,
			ResumeVersionID: id,
			Version:         version,
		}
	case "ResumeVersionStarted":
		aggregateType = "ResumeVersion"
		payload = events.ResumeVersionStarted{
			EventID:         metadata.EventID,
			OccurredAt:      metadata.OccurredAt,
			ResumeVersionID: id,
			Version:         version,
		}
	case "ResumeActiveVersionChanged":
		aggregateType = "Resume"
		payload = events.ResumeActiveVersionChanged{
			EventID:    metadata.EventID,
			OccurredAt: metadata.OccurredAt,
			ResumeID:   id,
			Version:    version,
		}
	case "ResumeChanged":
		aggregateType = "Resume"
		payload = events.ResumeChanged{
			EventID:    metadata.EventID,
			OccurredAt: metadata.OccurredAt,
			ResumeID:   id,
			Version:    version,
		}
	case "ResumeDeleted":
		aggregateType = "Resume"
		payload = events.ResumeDeleted{
			EventID:    metadata.EventID,
			OccurredAt: metadata.OccurredAt,
			ResumeID:   id,
			Version:    version,
		}
	default:
		return fmt.Errorf("unsupported candidate event %q", kind)
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode candidate event: %w", err)
	}
	return s.outbox.Create(ctx, events.Message{
		ID:               s.ids.New(),
		EventID:          metadata.EventID,
		AggregateID:      id,
		AggregateType:    aggregateType,
		AggregateVersion: version,
		EventType:        kind,
		Payload:          data,
		OccurredAt:       metadata.OccurredAt,
	})
}

type ResumeRecorder struct {
	ids    IDs
	clock  Clock
	outbox Outbox
}

func NewResumeRecorder(ids IDs, clock Clock, outbox Outbox) *ResumeRecorder {
	return &ResumeRecorder{
		ids:    ids,
		clock:  clock,
		outbox: outbox,
	}
}
