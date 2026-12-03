package event

import "github.com/google/uuid"

type ExperienceChanged struct {
	Metadata
	ExperienceID uuid.UUID `json:"experience_id"`
	Version      int64     `json:"version,string"`
}

func NewExperienceChanged(metadata Metadata, id uuid.UUID, version int64) Event {
	return ExperienceChanged{
		Metadata:     metadata,
		ExperienceID: id,
		Version:      version,
	}
}

func (ExperienceChanged) EventType() string { return "ExperienceChanged" }

func (ExperienceChanged) AggregateType() string { return "Experience" }

func (e ExperienceChanged) AggregateID() uuid.UUID { return e.ExperienceID }

func (e ExperienceChanged) AggregateVersion() int64 { return e.Version }
