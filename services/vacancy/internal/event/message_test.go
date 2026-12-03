package event

import (
	"encoding/json"
	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
	"reflect"
	"testing"
	"time"
)

func TestEventObjectsPreservePayloadAndEnvelope(t *testing.T) {
	entity := &domain.Vacancy{
		ID:        uuid.New(),
		CompanyID: uuid.New(),
		Version:   9007199254740993,
		Status:    domain.StatusPublished,
		UpdatedAt: time.Now().UTC(),
	}
	types := map[reflect.Type]bool{}
	for _, test := range []struct {
		factory Factory
		kind    string
	}{
		{NewVacancyDraftCreated, "vacancy.draft_created"},
		{NewVacancyUpdated, "vacancy.updated"},
		{NewVacancyPublished, "vacancy.published"},
		{NewVacancyArchived, "vacancy.archived"},
		{NewVacancyRestored, "vacancy.restored"},
		{NewVacancyClosed, "vacancy.closed"},
	} {
		original := test.factory(Metadata{
			EventID:    uuid.New(),
			OccurredAt: entity.UpdatedAt,
		}, entity)
		eventType := reflect.TypeOf(original)
		if types[eventType] {
			t.Fatalf("events share one payload type: %v", eventType)
		}

		types[eventType] = true
		message, err := NewMessage(uuid.New(), original)
		if err != nil {
			t.Fatal(err)
		}

		var decoded struct {
			Metadata
			VacancyID uuid.UUID     `json:"vacancy_id"`
			CompanyID uuid.UUID     `json:"company_id"`
			Version   int64         `json:"version"`
			Status    domain.Status `json:"status"`
		}
		if err := json.Unmarshal(message.Payload, &decoded); err != nil {
			t.Fatal(err)
		}

		if message.EventType != test.kind || message.AggregateID != entity.ID || decoded.VacancyID != entity.ID || decoded.CompanyID != entity.CompanyID || decoded.Version != entity.Version || decoded.Version != message.AggregateVersion || decoded.Status != entity.Status || decoded.EventID != message.EventID || !decoded.OccurredAt.Equal(message.OccurredAt) {
			t.Fatalf("event data diverged from its envelope: %s", test.kind)
		}
	}
}
