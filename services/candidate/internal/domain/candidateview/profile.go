// Package candidateview defines query projections independent of aggregate hydration.
package candidateview

import (
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/education"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumepreference"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

// Card deliberately excludes identity, contacts, files and upload URLs.
type Card struct {
	CreatedAt    time.Time
	CandidateID  uuid.UUID
	Details      profile.Details
	SearchStatus profile.SearchStatus
	Skills       []skillset.Skill
	Preferences  preferences.Details
}
type Experience struct {
	CandidateID uuid.UUID
	value.Revision
	ID      uuid.UUID
	Details experience.Details
}
type Education struct {
	CandidateID uuid.UUID
	value.Revision
	ID      uuid.UUID
	Details education.Details
}
type Document struct {
	Card        Card
	Experiences []Experience
	Educations  []Education
}

// OwnProfile includes independent concurrency tokens for every editable aggregate.
type OwnProfile struct {
	Profile          profile.State
	Experiences      []experience.State
	Educations       []education.State
	Skills           skillset.State
	Preferences      preferences.State
	ResumePreference resumepreference.State
}
type Cursor struct {
	CreatedAt time.Time
	ID        uuid.UUID
}
type Page struct {
	Candidates []Card
	Next       *Cursor
}
