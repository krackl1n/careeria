package event

import "github.com/google/uuid"

type ResumeVersionChanged struct {
	Metadata
	ResumeVersionID uuid.UUID `json:"resume_version_id"`
	Version         int64     `json:"version,string"`
}

func NewResumeVersionChanged(metadata Metadata, id uuid.UUID, version int64) Event {
	return ResumeVersionChanged{
		Metadata:        metadata,
		ResumeVersionID: id,
		Version:         version,
	}
}

func (ResumeVersionChanged) EventType() string { return "ResumeVersionChanged" }

func (ResumeVersionChanged) AggregateType() string { return "ResumeVersion" }

func (e ResumeVersionChanged) AggregateID() uuid.UUID { return e.ResumeVersionID }

func (e ResumeVersionChanged) AggregateVersion() int64 { return e.Version }
