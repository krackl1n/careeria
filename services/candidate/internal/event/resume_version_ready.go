package event

import "github.com/google/uuid"

type ResumeVersionReady struct {
	Metadata
	ResumeVersionID uuid.UUID `json:"resume_version_id"`
	Version         int64     `json:"version,string"`
}

func NewResumeVersionReady(metadata Metadata, id uuid.UUID, version int64) Event {
	return ResumeVersionReady{
		Metadata:        metadata,
		ResumeVersionID: id,
		Version:         version,
	}
}

func (ResumeVersionReady) EventType() string { return "ResumeVersionReady" }

func (ResumeVersionReady) AggregateType() string { return "ResumeVersion" }

func (e ResumeVersionReady) AggregateID() uuid.UUID { return e.ResumeVersionID }

func (e ResumeVersionReady) AggregateVersion() int64 { return e.Version }
