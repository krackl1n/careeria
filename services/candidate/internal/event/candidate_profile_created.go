package event

import "github.com/google/uuid"

type CandidateProfileCreated struct {
	Metadata
	CandidateID uuid.UUID `json:"candidate_id"`
	Version     int64     `json:"version,string"`
}

func NewCandidateProfileCreated(metadata Metadata, id uuid.UUID, version int64) Event {
	return CandidateProfileCreated{
		Metadata:    metadata,
		CandidateID: id,
		Version:     version,
	}
}

func (CandidateProfileCreated) EventType() string { return "CandidateProfileCreated" }

func (CandidateProfileCreated) AggregateType() string { return "CandidateProfile" }

func (e CandidateProfileCreated) AggregateID() uuid.UUID { return e.CandidateID }

func (e CandidateProfileCreated) AggregateVersion() int64 { return e.Version }
