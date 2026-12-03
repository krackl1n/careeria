package event

import "github.com/google/uuid"

type CandidateVisibilityChanged struct {
	Metadata
	CandidateID uuid.UUID `json:"candidate_id"`
	Version     int64     `json:"version,string"`
}

func NewCandidateVisibilityChanged(metadata Metadata, id uuid.UUID, version int64) Event {
	return CandidateVisibilityChanged{
		Metadata:    metadata,
		CandidateID: id,
		Version:     version,
	}
}

func (CandidateVisibilityChanged) EventType() string { return "CandidateVisibilityChanged" }

func (CandidateVisibilityChanged) AggregateType() string { return "CandidateProfile" }

func (e CandidateVisibilityChanged) AggregateID() uuid.UUID { return e.CandidateID }

func (e CandidateVisibilityChanged) AggregateVersion() int64 { return e.Version }
