package events

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	events "github.com/krackl1n/careeria/services/vacancy/internal/domain/event"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
)

type IDs interface{ New() uuid.UUID }
type Outbox interface {
	Create(context.Context, events.Message) error
}

type Recorder struct {
	IDs    IDs
	Outbox Outbox
}

func (s *Recorder) Publish(ctx context.Context, kind string, entity *domain.Vacancy) error {
	metadata := events.Metadata{
		EventID:    s.IDs.New(),
		OccurredAt: entity.UpdatedAt,
	}
	var payload any
	switch kind {
	case "vacancy.archived":
		payload = events.VacancyArchived{
			EventID:    metadata.EventID,
			OccurredAt: metadata.OccurredAt,
			VacancyID:  entity.ID,
			CompanyID:  entity.CompanyID,
			Version:    entity.Version,
			Status:     entity.Status,
		}
	case "vacancy.published":
		payload = events.VacancyPublished{
			EventID:    metadata.EventID,
			OccurredAt: metadata.OccurredAt,
			VacancyID:  entity.ID,
			CompanyID:  entity.CompanyID,
			Version:    entity.Version,
			Status:     entity.Status,
		}
	case "vacancy.updated":
		payload = events.VacancyUpdated{
			EventID:    metadata.EventID,
			OccurredAt: metadata.OccurredAt,
			VacancyID:  entity.ID,
			CompanyID:  entity.CompanyID,
			Version:    entity.Version,
			Status:     entity.Status,
		}
	case "vacancy.draft_created":
		payload = events.VacancyDraftCreated{
			EventID:    metadata.EventID,
			OccurredAt: metadata.OccurredAt,
			VacancyID:  entity.ID,
			CompanyID:  entity.CompanyID,
			Version:    entity.Version,
			Status:     entity.Status,
		}
	case "vacancy.restored":
		payload = events.VacancyRestored{
			EventID:    metadata.EventID,
			OccurredAt: metadata.OccurredAt,
			VacancyID:  entity.ID,
			CompanyID:  entity.CompanyID,
			Version:    entity.Version,
			Status:     entity.Status,
		}
	case "vacancy.closed":
		payload = events.VacancyClosed{
			EventID:    metadata.EventID,
			OccurredAt: metadata.OccurredAt,
			VacancyID:  entity.ID,
			CompanyID:  entity.CompanyID,
			Version:    entity.Version,
			Status:     entity.Status,
		}
	default:
		return fmt.Errorf("unsupported vacancy event %q", kind)
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode vacancy event: %w", err)
	}
	return s.Outbox.Create(ctx, events.Message{
		ID:               s.IDs.New(),
		EventID:          metadata.EventID,
		AggregateID:      entity.ID,
		AggregateVersion: entity.Version,
		EventType:        kind,
		Payload:          data,
		OccurredAt:       metadata.OccurredAt,
	})
}
