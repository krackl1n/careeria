package event

import "github.com/google/uuid"

type ResumeVersionCancelled struct {
	Metadata
	ResumeVersionID uuid.UUID `json:"resume_version_id"`
	Version         int64     `json:"version,string"`
}

func NewResumeVersionCancelled(metadata Metadata, id uuid.UUID, version int64) Event {
	return ResumeVersionCancelled{
		Metadata:        metadata,
		ResumeVersionID: id,
		Version:         version,
	}
}

func (ResumeVersionCancelled) EventType() string { return "ResumeVersionCancelled" }

func (ResumeVersionCancelled) AggregateType() string { return "ResumeVersion" }

func (e ResumeVersionCancelled) AggregateID() uuid.UUID { return e.ResumeVersionID }

func (e ResumeVersionCancelled) AggregateVersion() int64 { return e.Version }
