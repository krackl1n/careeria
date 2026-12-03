package event

import "github.com/google/uuid"

type ResumeDeleted struct {
	Metadata
	ResumeID uuid.UUID `json:"resume_id"`
	Version  int64     `json:"version,string"`
}

func NewResumeDeleted(metadata Metadata, id uuid.UUID, version int64) Event {
	return ResumeDeleted{
		Metadata: metadata,
		ResumeID: id,
		Version:  version,
	}
}

func (ResumeDeleted) EventType() string { return "ResumeDeleted" }

func (ResumeDeleted) AggregateType() string { return "Resume" }

func (e ResumeDeleted) AggregateID() uuid.UUID { return e.ResumeID }

func (e ResumeDeleted) AggregateVersion() int64 { return e.Version }
