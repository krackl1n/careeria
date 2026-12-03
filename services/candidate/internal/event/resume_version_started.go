package event

import "github.com/google/uuid"

type ResumeVersionStarted struct {
	Metadata
	ResumeVersionID uuid.UUID `json:"resume_version_id"`
	Version         int64     `json:"version,string"`
}

func NewResumeVersionStarted(metadata Metadata, id uuid.UUID, version int64) Event {
	return ResumeVersionStarted{
		Metadata:        metadata,
		ResumeVersionID: id,
		Version:         version,
	}
}

func (ResumeVersionStarted) EventType() string { return "ResumeVersionStarted" }

func (ResumeVersionStarted) AggregateType() string { return "ResumeVersion" }

func (e ResumeVersionStarted) AggregateID() uuid.UUID { return e.ResumeVersionID }

func (e ResumeVersionStarted) AggregateVersion() int64 { return e.Version }
