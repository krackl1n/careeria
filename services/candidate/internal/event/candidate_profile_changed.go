package event

import "github.com/google/uuid"

type CandidateProfileChanged struct {
	Metadata
	CandidateID uuid.UUID `json:"candidate_id"`
	Version     int64     `json:"version,string"`
}

func NewCandidateProfileChanged(metadata Metadata, id uuid.UUID, version int64) Event {
	return CandidateProfileChanged{
		Metadata:    metadata,
		CandidateID: id,
		Version:     version,
	}
}

func (CandidateProfileChanged) EventType() string { return "CandidateProfileChanged" }

func (CandidateProfileChanged) AggregateType() string { return "CandidateProfile" }

func (e CandidateProfileChanged) AggregateID() uuid.UUID { return e.CandidateID }

func (e CandidateProfileChanged) AggregateVersion() int64 { return e.Version }
