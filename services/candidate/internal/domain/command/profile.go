package command

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/education"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"
)

// ActorID is supplied by the trusted transport context, never by client ownership data.
type Target struct {
	ActorID, CandidateID   uuid.UUID
	ExpectedProfileVersion int64
}
type CreateProfile struct {
	ActorID, RequestID uuid.UUID
	Details            profile.Details
}
type Field[T any] struct {
	Set   bool
	Value T
}
type ProfilePatch struct {
	DisplayName, Headline, About, Location, Timezone Field[string]
	Links                                            Field[[]profile.Link]
}
type UpdateProfile struct {
	Target
	Patch ProfilePatch
}
type ChangeSearchStatus struct {
	Target
	Status profile.SearchStatus
}
type ChangeVisibility struct {
	Target
	Visibility profile.Visibility
	Contacts   profile.ContactVisibility
}
type AddExperience struct {
	Target
	RequestID uuid.UUID
	Details   experience.Details
}
type UpdateExperience struct {
	Target
	ID              uuid.UUID
	ExpectedVersion int64
	Details         experience.Details
}
type RemoveExperience struct {
	Target
	ID              uuid.UUID
	ExpectedVersion int64
}
type AddEducation struct {
	Target
	RequestID uuid.UUID
	Details   education.Details
}
type UpdateEducation struct {
	Target
	ID              uuid.UUID
	ExpectedVersion int64
	Details         education.Details
}
type RemoveEducation struct {
	Target
	ID              uuid.UUID
	ExpectedVersion int64
}
type SetSkills struct {
	Target
	ExpectedVersion int64
	Skills          []skillset.Skill
}
type UpdatePreferences struct {
	Target
	ExpectedVersion int64
	Details         preferences.Details
}
type ExperienceResult struct {
	Experience     *experience.Experience
	ProfileVersion int64
}
type EducationResult struct {
	Education      *education.Education
	ProfileVersion int64
}
type SkillsResult struct {
	Skills         *skillset.SkillSet
	ProfileVersion int64
}
type PreferencesResult struct {
	Preferences    *preferences.Preferences
	ProfileVersion int64
}
