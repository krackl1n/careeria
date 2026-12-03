package event

import "github.com/google/uuid"

type CandidateSkillsChanged struct {
	Metadata
	CandidateID uuid.UUID `json:"candidate_id"`
	Version     int64     `json:"version,string"`
}

func NewCandidateSkillsChanged(metadata Metadata, id uuid.UUID, version int64) Event {
	return CandidateSkillsChanged{
		Metadata:    metadata,
		CandidateID: id,
		Version:     version,
	}
}

func (CandidateSkillsChanged) EventType() string { return "CandidateSkillsChanged" }

func (CandidateSkillsChanged) AggregateType() string { return "CandidateSkillSet" }

func (e CandidateSkillsChanged) AggregateID() uuid.UUID { return e.CandidateID }

func (e CandidateSkillsChanged) AggregateVersion() int64 { return e.Version }
