package event

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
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
			"ResumeVersionChanged",
			ResumeVersionChanged{
				EventID:         meta.EventID,
				OccurredAt:      meta.OccurredAt,
				ResumeVersionID: id,
				Version:         version,
			},
		},
		{
			"ExperienceChanged",
			ExperienceChanged{
				EventID:      meta.EventID,
				OccurredAt:   meta.OccurredAt,
				ExperienceID: id,
				Version:      version,
			},
		},
		{
			"CandidateVisibilityChanged",
			CandidateVisibilityChanged{
				EventID:     meta.EventID,
				OccurredAt:  meta.OccurredAt,
				CandidateID: id,
				Version:     version,
			},
		},
		{
			"ResumeVersionReady",
			ResumeVersionReady{
				EventID:         meta.EventID,
				OccurredAt:      meta.OccurredAt,
				ResumeVersionID: id,
				Version:         version,
			},
		},
		{
			"ResumeVersionExpired",
			ResumeVersionExpired{
				EventID:         meta.EventID,
				OccurredAt:      meta.OccurredAt,
				ResumeVersionID: id,
				Version:         version,
			},
		},
		{
			"CandidateProfileCreated",
			CandidateProfileCreated{
				EventID:     meta.EventID,
				OccurredAt:  meta.OccurredAt,
				CandidateID: id,
				Version:     version,
			},
		},
		{
			"CareerPreferencesChanged",
			CareerPreferencesChanged{
				EventID:     meta.EventID,
				OccurredAt:  meta.OccurredAt,
				CandidateID: id,
				Version:     version,
			},
		},
		{
			"CandidateProfileRestored",
			CandidateProfileRestored{
				EventID:     meta.EventID,
				OccurredAt:  meta.OccurredAt,
				CandidateID: id,
				Version:     version,
			},
		},
		{
			"PrimaryResumeChanged",
			PrimaryResumeChanged{
				EventID:     meta.EventID,
				OccurredAt:  meta.OccurredAt,
				CandidateID: id,
				Version:     version,
			},
		},
		{
			"CandidateProfileArchived",
			CandidateProfileArchived{
				EventID:     meta.EventID,
				OccurredAt:  meta.OccurredAt,
				CandidateID: id,
				Version:     version,
			},
		},
		{
			"ResumeVersionCancelled",
			ResumeVersionCancelled{
				EventID:         meta.EventID,
				OccurredAt:      meta.OccurredAt,
				ResumeVersionID: id,
				Version:         version,
			},
		},
		{
			"CandidateProfileChanged",
			CandidateProfileChanged{
				EventID:     meta.EventID,
				OccurredAt:  meta.OccurredAt,
				CandidateID: id,
				Version:     version,
			},
		},
		{
			"ResumeVersionStarted",
			ResumeVersionStarted{
				EventID:         meta.EventID,
				OccurredAt:      meta.OccurredAt,
				ResumeVersionID: id,
				Version:         version,
			},
		},
		{
			"EducationChanged",
			EducationChanged{
				EventID:     meta.EventID,
				OccurredAt:  meta.OccurredAt,
				EducationID: id,
				Version:     version,
			},
		},
		{
			"CandidateSkillsChanged",
			CandidateSkillsChanged{
				EventID:     meta.EventID,
				OccurredAt:  meta.OccurredAt,
				CandidateID: id,
				Version:     version,
			},
		},
		{
			"ResumeActiveVersionChanged",
			ResumeActiveVersionChanged{
				EventID:    meta.EventID,
				OccurredAt: meta.OccurredAt,
				ResumeID:   id,
				Version:    version,
			},
		},
		{
			"ResumeChanged",
			ResumeChanged{
				EventID:    meta.EventID,
				OccurredAt: meta.OccurredAt,
				ResumeID:   id,
				Version:    version,
			},
		},
		{
			"ResumeDeleted",
			ResumeDeleted{
				EventID:    meta.EventID,
				OccurredAt: meta.OccurredAt,
				ResumeID:   id,
				Version:    version,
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
			if string(fields["version"]) != `"9007199254740993"` {
				t.Fatal("event version lost precision")
			}
		})
	}
}
