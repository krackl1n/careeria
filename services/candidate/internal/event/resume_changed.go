package event

import "github.com/google/uuid"

type ResumeChanged struct {
	Metadata
	ResumeID uuid.UUID `json:"resume_id"`
	Version  int64     `json:"version,string"`
}

func NewResumeChanged(metadata Metadata, id uuid.UUID, version int64) Event {
	return ResumeChanged{
		Metadata: metadata,
		ResumeID: id,
		Version:  version,
	}
}

func (ResumeChanged) EventType() string { return "ResumeChanged" }

func (ResumeChanged) AggregateType() string { return "Resume" }

func (e ResumeChanged) AggregateID() uuid.UUID { return e.ResumeID }

func (e ResumeChanged) AggregateVersion() int64 { return e.Version }
