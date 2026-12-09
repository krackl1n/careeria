package event

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
)

func TestEventSerialization(t *testing.T) {
	const version int64 = 9007199254740993
	id := uuid.New()
	meta := Metadata{
		EventID:    uuid.New(),
		OccurredAt: time.Now().UTC(),
	}
	for _, tt := range []struct {
		name    string
		payload any
	}{
		{
			"VacancyArchived",
			VacancyArchived{
				EventID:    meta.EventID,
				OccurredAt: meta.OccurredAt,
				VacancyID:  id,
				CompanyID:  id,
				Version:    version,
				Status:     domain.StatusPublished,
			},
		},
		{
			"VacancyPublished",
			VacancyPublished{
				EventID:    meta.EventID,
				OccurredAt: meta.OccurredAt,
				VacancyID:  id,
				CompanyID:  id,
				Version:    version,
				Status:     domain.StatusPublished,
			},
		},
		{
			"VacancyUpdated",
			VacancyUpdated{
				EventID:    meta.EventID,
				OccurredAt: meta.OccurredAt,
				VacancyID:  id,
				CompanyID:  id,
				Version:    version,
				Status:     domain.StatusPublished,
			},
		},
		{
			"VacancyDraftCreated",
			VacancyDraftCreated{
				EventID:    meta.EventID,
				OccurredAt: meta.OccurredAt,
				VacancyID:  id,
				CompanyID:  id,
				Version:    version,
				Status:     domain.StatusPublished,
			},
		},
		{
			"VacancyRestored",
			VacancyRestored{
				EventID:    meta.EventID,
				OccurredAt: meta.OccurredAt,
				VacancyID:  id,
				CompanyID:  id,
				Version:    version,
				Status:     domain.StatusPublished,
			},
		},
		{
			"VacancyClosed",
			VacancyClosed{
				EventID:    meta.EventID,
				OccurredAt: meta.OccurredAt,
				VacancyID:  id,
				CompanyID:  id,
				Version:    version,
				Status:     domain.StatusPublished,
			},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(tt.payload)
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(data, &fields); err != nil {
				t.Fatal(err)
			}
			var decoded Metadata
			if err := json.Unmarshal(data, &decoded); err != nil {
				t.Fatal(err)
			}
			if decoded.EventID != meta.EventID || !decoded.OccurredAt.Equal(meta.OccurredAt) {
				t.Fatal("event metadata lost")
			}
			if string(fields["version"]) != `9007199254740993` {
				t.Fatal("event version lost precision")
			}
		})
	}
}
