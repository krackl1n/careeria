package candidateprofile

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/clock"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/education"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumepreference"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"
	"github.com/krackl1n/careeria/services/candidate/internal/event"
)

type EducationRepository interface {
	Get(context.Context, uuid.UUID) (*education.Education, error)
	Create(context.Context, *education.Education, uuid.UUID, string) error
	Update(context.Context, *education.Education, int64) error
	GetByCreateRequest(context.Context, uuid.UUID) (*education.Education, string, error)
	Delete(context.Context, uuid.UUID, uuid.UUID, int64) error
}

type ExperienceRepository interface {
	Get(context.Context, uuid.UUID) (*experience.Experience, error)
	Create(context.Context, *experience.Experience, uuid.UUID, string) error
	Update(context.Context, *experience.Experience, int64) error
	GetByCreateRequest(context.Context, uuid.UUID) (*experience.Experience, string, error)
	Delete(context.Context, uuid.UUID, uuid.UUID, int64) error
}

type PreferencesRepository interface {
	Get(context.Context, uuid.UUID) (*preferences.Preferences, error)
	Create(context.Context, *preferences.Preferences) error
	Update(context.Context, *preferences.Preferences, int64) error
}

type ResumePreferenceRepository interface {
	Get(context.Context, uuid.UUID) (*resumepreference.Preference, error)
	Create(context.Context, *resumepreference.Preference) error
	Update(context.Context, *resumepreference.Preference, int64) error
}

type SkillSetRepository interface {
	Get(context.Context, uuid.UUID) (*skillset.SkillSet, error)
	Create(context.Context, *skillset.SkillSet) error
	Update(context.Context, *skillset.SkillSet, int64) error
}

type ProfileRepository interface {
	Get(context.Context, uuid.UUID) (*profile.Profile, error)
	Create(context.Context, *profile.Profile, uuid.UUID, string) error
	Update(context.Context, *profile.Profile, int64) error
	GetByCreateRequest(context.Context, uuid.UUID) (*profile.Profile, string, error)
	GetByIdentity(context.Context, uuid.UUID) (*profile.Profile, error)
	GuardActive(context.Context, uuid.UUID, uuid.UUID, int64, time.Time) (int64, error)
}

type OutboxWriter interface {
	Create(context.Context, event.Message) error
}

type TransactionManager interface {
	Do(context.Context, func(context.Context) error) error
}

type IDGenerator interface{ New() uuid.UUID }

type Dependencies struct {
	Profiles          ProfileRepository
	Outbox            OutboxWriter
	Transactions      TransactionManager
	Clock             clock.Clock
	IDs               IDGenerator
	Experiences       ExperienceRepository
	Educations        EducationRepository
	Skills            SkillSetRepository
	Preferences       PreferencesRepository
	ResumePreferences ResumePreferenceRepository
}

type Service struct {
	deps Dependencies
}

func NewService(deps Dependencies) (*Service, error) {
	if deps.Profiles == nil || deps.Outbox == nil || deps.Transactions == nil || deps.Clock == nil || deps.IDs == nil {
		return nil, domain.ErrInvalid
	}

	if deps.Experiences == nil || deps.Educations == nil || deps.Skills == nil || deps.Preferences == nil || deps.ResumePreferences == nil {
		return nil, domain.ErrInvalid
	}

	return &Service{deps: deps}, nil
}
