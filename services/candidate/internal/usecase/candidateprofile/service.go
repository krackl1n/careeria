package candidateprofile

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/education"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumepreference"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"
)

type EducationRepository interface {
	Get(context.Context, uuid.UUID) (*education.Education, error)
	Create(context.Context, *education.Education, uuid.UUID, string) error
	Update(context.Context, *education.Education, int64) error
	Delete(context.Context, uuid.UUID, uuid.UUID, int64) error
}

type ExperienceRepository interface {
	Get(context.Context, uuid.UUID) (*experience.Experience, error)
	Create(context.Context, *experience.Experience, uuid.UUID, string) error
	Update(context.Context, *experience.Experience, int64) error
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
	GetByIdentity(context.Context, uuid.UUID) (*profile.Profile, error)
	GuardActive(context.Context, uuid.UUID, uuid.UUID, int64, time.Time) (int64, error)
}

type TransactionManager interface {
	Do(context.Context, func(context.Context) error) error
}

type IDGenerator interface{ New() uuid.UUID }

type CreationReader interface {
	Profile(context.Context, uuid.UUID) (*profile.Profile, string, error)
	Experience(context.Context, uuid.UUID) (*experience.Experience, string, error)
	Education(context.Context, uuid.UUID) (*education.Education, string, error)
}

type Fingerprints interface {
	Profile(uuid.UUID, profile.Presentation) (string, error)
	Experience(uuid.UUID, uuid.UUID, experience.Employment) (string, error)
	Education(uuid.UUID, uuid.UUID, education.Studies) (string, error)
}

type Clock interface{ Now() time.Time }

type Access interface {
	Profile(context.Context, uuid.UUID, uuid.UUID) (*profile.Profile, error)
	Guard(context.Context, uuid.UUID, uuid.UUID, int64) (int64, error)
}

type EventRecorder interface {
	Publish(context.Context, string, uuid.UUID, int64) error
}

type Dependencies struct {
	Events            EventRecorder
	Access            Access
	Creations         CreationReader
	Fingerprints      Fingerprints
	Profiles          ProfileRepository
	Transactions      TransactionManager
	Clock             Clock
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
	if deps.Fingerprints == nil {
		return nil, fmt.Errorf("initialize candidateprofile: %w: fingerprints are required", domain.ErrInvalid)
	}
	if deps.Creations == nil {
		return nil, fmt.Errorf("initialize candidateprofile: %w: Creations is required", domain.ErrInvalid)
	}
	if deps.Access == nil {
		return nil, fmt.Errorf("initialize candidateprofile: %w: access facade is required", domain.ErrInvalid)
	}
	if deps.Profiles == nil {
		return nil, fmt.Errorf("initialize candidateprofile: %w: Profiles is required", domain.ErrInvalid)
	}
	if deps.Events == nil {
		return nil, fmt.Errorf("initialize candidateprofile: %w: event recorder is required", domain.ErrInvalid)
	}
	if deps.Transactions == nil {
		return nil, fmt.Errorf("initialize candidateprofile: %w: Transactions is required", domain.ErrInvalid)
	}
	if deps.Clock == nil {
		return nil, fmt.Errorf("initialize candidateprofile: %w: Clock is required", domain.ErrInvalid)
	}
	if deps.IDs == nil {
		return nil, fmt.Errorf("initialize candidateprofile: %w: IDs is required", domain.ErrInvalid)
	}

	if deps.Experiences == nil {
		return nil, fmt.Errorf("initialize candidateprofile: %w: Experiences is required", domain.ErrInvalid)
	}
	if deps.Educations == nil {
		return nil, fmt.Errorf("initialize candidateprofile: %w: Educations is required", domain.ErrInvalid)
	}
	if deps.Skills == nil {
		return nil, fmt.Errorf("initialize candidateprofile: %w: Skills is required", domain.ErrInvalid)
	}
	if deps.Preferences == nil {
		return nil, fmt.Errorf("initialize candidateprofile: %w: Preferences is required", domain.ErrInvalid)
	}
	if deps.ResumePreferences == nil {
		return nil, fmt.Errorf("initialize candidateprofile: %w: ResumePreferences is required", domain.ErrInvalid)
	}

	return &Service{deps: deps}, nil
}
