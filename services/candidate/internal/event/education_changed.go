package event

import "github.com/google/uuid"

type EducationChanged struct {
	Metadata
	EducationID uuid.UUID `json:"education_id"`
	Version     int64     `json:"version,string"`
}

func NewEducationChanged(metadata Metadata, id uuid.UUID, version int64) Event {
	return EducationChanged{
		Metadata:    metadata,
		EducationID: id,
		Version:     version,
	}
}

func (EducationChanged) EventType() string { return "EducationChanged" }

func (EducationChanged) AggregateType() string { return "Education" }

func (e EducationChanged) AggregateID() uuid.UUID { return e.EducationID }

func (e EducationChanged) AggregateVersion() int64 { return e.Version }
