package event

import "github.com/google/uuid"

type CandidateProfileArchived struct {
	Metadata
	CandidateID uuid.UUID `json:"candidate_id"`
	Version     int64     `json:"version,string"`
}

func NewCandidateProfileArchived(metadata Metadata, id uuid.UUID, version int64) Event {
	return CandidateProfileArchived{
		Metadata:    metadata,
		CandidateID: id,
		Version:     version,
	}
}

func (CandidateProfileArchived) EventType() string { return "CandidateProfileArchived" }

func (CandidateProfileArchived) AggregateType() string { return "CandidateProfile" }

func (e CandidateProfileArchived) AggregateID() uuid.UUID { return e.CandidateID }

func (e CandidateProfileArchived) AggregateVersion() int64 { return e.Version }
