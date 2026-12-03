package event

import "github.com/google/uuid"

type PrimaryResumeChanged struct {
	Metadata
	CandidateID uuid.UUID `json:"candidate_id"`
	Version     int64     `json:"version,string"`
}

func NewPrimaryResumeChanged(metadata Metadata, id uuid.UUID, version int64) Event {
	return PrimaryResumeChanged{
		Metadata:    metadata,
		CandidateID: id,
		Version:     version,
	}
}

func (PrimaryResumeChanged) EventType() string { return "PrimaryResumeChanged" }

func (PrimaryResumeChanged) AggregateType() string { return "CandidateResumePreference" }

func (e PrimaryResumeChanged) AggregateID() uuid.UUID { return e.CandidateID }

func (e PrimaryResumeChanged) AggregateVersion() int64 { return e.Version }
