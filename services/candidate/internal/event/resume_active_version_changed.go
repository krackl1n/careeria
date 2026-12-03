package event

import "github.com/google/uuid"

type ResumeActiveVersionChanged struct {
	Metadata
	ResumeID uuid.UUID `json:"resume_id"`
	Version  int64     `json:"version,string"`
}

func NewResumeActiveVersionChanged(metadata Metadata, id uuid.UUID, version int64) Event {
	return ResumeActiveVersionChanged{
		Metadata: metadata,
		ResumeID: id,
		Version:  version,
	}
}

func (ResumeActiveVersionChanged) EventType() string { return "ResumeActiveVersionChanged" }

func (ResumeActiveVersionChanged) AggregateType() string { return "Resume" }

func (e ResumeActiveVersionChanged) AggregateID() uuid.UUID { return e.ResumeID }

func (e ResumeActiveVersionChanged) AggregateVersion() int64 { return e.Version }
