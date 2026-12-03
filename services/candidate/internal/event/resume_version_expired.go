package event

import "github.com/google/uuid"

type ResumeVersionExpired struct {
	Metadata
	ResumeVersionID uuid.UUID `json:"resume_version_id"`
	Version         int64     `json:"version,string"`
}

func NewResumeVersionExpired(metadata Metadata, id uuid.UUID, version int64) Event {
	return ResumeVersionExpired{
		Metadata:        metadata,
		ResumeVersionID: id,
		Version:         version,
	}
}

func (ResumeVersionExpired) EventType() string { return "ResumeVersionExpired" }

func (ResumeVersionExpired) AggregateType() string { return "ResumeVersion" }

func (e ResumeVersionExpired) AggregateID() uuid.UUID { return e.ResumeVersionID }

func (e ResumeVersionExpired) AggregateVersion() int64 { return e.Version }
