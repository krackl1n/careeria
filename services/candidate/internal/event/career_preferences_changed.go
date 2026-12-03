package event

import "github.com/google/uuid"

type CareerPreferencesChanged struct {
	Metadata
	CandidateID uuid.UUID `json:"candidate_id"`
	Version     int64     `json:"version,string"`
}

func NewCareerPreferencesChanged(metadata Metadata, id uuid.UUID, version int64) Event {
	return CareerPreferencesChanged{
		Metadata:    metadata,
		CandidateID: id,
		Version:     version,
	}
}

func (CareerPreferencesChanged) EventType() string { return "CareerPreferencesChanged" }

func (CareerPreferencesChanged) AggregateType() string { return "CareerPreferences" }

func (e CareerPreferencesChanged) AggregateID() uuid.UUID { return e.CandidateID }

func (e CareerPreferencesChanged) AggregateVersion() int64 { return e.Version }
