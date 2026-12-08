package events

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	events "github.com/krackl1n/careeria/services/candidate/internal/domain/event"
)

func (s *ProfileRecorder) Publish(ctx context.Context, kind string, id uuid.UUID, version int64) error {
	metadata := events.Metadata{
		EventID:    s.ids.New(),
		OccurredAt: s.clock.Now().UTC().Truncate(time.Microsecond),
	}
	var payload any
	var aggregateType string
	switch kind {
	case "ExperienceChanged":
		aggregateType = "Experience"
		payload = events.ExperienceChanged{
			EventID:      metadata.EventID,
			OccurredAt:   metadata.OccurredAt,
			ExperienceID: id,
			Version:      version,
		}
	case "CandidateVisibilityChanged":
		aggregateType = "CandidateProfile"
		payload = events.CandidateVisibilityChanged{
			EventID:     metadata.EventID,
			OccurredAt:  metadata.OccurredAt,
			CandidateID: id,
			Version:     version,
		}
	case "CandidateProfileCreated":
		aggregateType = "CandidateProfile"
		payload = events.CandidateProfileCreated{
			EventID:     metadata.EventID,
			OccurredAt:  metadata.OccurredAt,
			CandidateID: id,
			Version:     version,
		}
	case "CareerPreferencesChanged":
		aggregateType = "CareerPreferences"
		payload = events.CareerPreferencesChanged{
			EventID:     metadata.EventID,
			OccurredAt:  metadata.OccurredAt,
			CandidateID: id,
			Version:     version,
		}
	case "CandidateProfileRestored":
		aggregateType = "CandidateProfile"
		payload = events.CandidateProfileRestored{
			EventID:     metadata.EventID,
			OccurredAt:  metadata.OccurredAt,
			CandidateID: id,
			Version:     version,
		}
	case "CandidateProfileArchived":
		aggregateType = "CandidateProfile"
		payload = events.CandidateProfileArchived{
			EventID:     metadata.EventID,
			OccurredAt:  metadata.OccurredAt,
			CandidateID: id,
			Version:     version,
		}
	case "CandidateProfileChanged":
		aggregateType = "CandidateProfile"
		payload = events.CandidateProfileChanged{
			EventID:     metadata.EventID,
			OccurredAt:  metadata.OccurredAt,
			CandidateID: id,
			Version:     version,
		}
	case "EducationChanged":
		aggregateType = "Education"
		payload = events.EducationChanged{
			EventID:     metadata.EventID,
			OccurredAt:  metadata.OccurredAt,
			EducationID: id,
			Version:     version,
		}
	case "CandidateSkillsChanged":
		aggregateType = "CandidateSkillSet"
		payload = events.CandidateSkillsChanged{
			EventID:     metadata.EventID,
			OccurredAt:  metadata.OccurredAt,
			CandidateID: id,
			Version:     version,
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

type ProfileRecorder struct {
	ids    IDs
	clock  Clock
	outbox Outbox
}

func NewProfileRecorder(ids IDs, clock Clock, outbox Outbox) *ProfileRecorder {
	return &ProfileRecorder{
		ids:    ids,
		clock:  clock,
		outbox: outbox,
	}
}
