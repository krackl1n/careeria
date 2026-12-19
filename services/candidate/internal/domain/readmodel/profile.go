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
)

type Card struct {
	CreatedAt    time.Time
	CandidateID  uuid.UUID
	Details      profile.Presentation
	SearchStatus profile.SearchStatus
	Skills       []skillset.Skill
	Preferences  preferences.CareerPlan
}

type Experience struct {
	CandidateID uuid.UUID
	Version     int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
	ID          uuid.UUID
	Details     experience.Employment
}

type Education struct {
	CandidateID uuid.UUID
	Version     int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
	ID          uuid.UUID
	Details     education.Studies
}

type Document struct {
	IdentityID  uuid.UUID
	Card        Card
	Experiences []Experience
	Educations  []Education
}

type OwnProfile struct {
	Profile          profile.Profile
	Experiences      []experience.Experience
	Educations       []education.Education
	Skills           skillset.SkillSet
	Preferences      preferences.Preferences
	ResumePreference resumepreference.Preference
}

type Cursor struct {
	CreatedAt time.Time
	ID        uuid.UUID
}

type Page struct {
	Candidates []Card
	Next       *Cursor
}
