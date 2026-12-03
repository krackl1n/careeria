package event

import "github.com/google/uuid"

type CandidateProfileRestored struct {
	Metadata
	CandidateID uuid.UUID `json:"candidate_id"`
	Version     int64     `json:"version,string"`
}

func NewCandidateProfileRestored(metadata Metadata, id uuid.UUID, version int64) Event {
	return CandidateProfileRestored{
		Metadata:    metadata,
		CandidateID: id,
		Version:     version,
	}
}

func (CandidateProfileRestored) EventType() string { return "CandidateProfileRestored" }

func (CandidateProfileRestored) AggregateType() string { return "CandidateProfile" }

func (e CandidateProfileRestored) AggregateID() uuid.UUID { return e.CandidateID }

func (e CandidateProfileRestored) AggregateVersion() int64 { return e.Version }
