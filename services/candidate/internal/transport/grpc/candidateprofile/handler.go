package candidateprofile

import (
	"context"
	"errors"

	uuid "github.com/google/uuid"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	education "github.com/krackl1n/careeria/services/candidate/internal/domain/education"
	experience "github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
	preferences "github.com/krackl1n/careeria/services/candidate/internal/domain/preferences"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	skillset "github.com/krackl1n/careeria/services/candidate/internal/domain/skillset"
	application "github.com/krackl1n/careeria/services/candidate/internal/usecase/candidateprofile"
)

type Service interface {
	UpdateProfile(
		ctx context.Context,
		actorID uuid.UUID,
		candidateID uuid.UUID,
		expectedProfileVersion int64,
		fields []profile.PresentationField,
		values profile.Presentation,
	) (*profile.Profile, error)
	UpdatePreferences(
		ctx context.Context,
		actorID uuid.UUID,
		candidateID uuid.UUID,
		expectedProfileVersion int64,
		expectedVersion int64,
		details preferences.CareerPlan,
	) (application.PreferencesResult, error)
	CreateProfile(ctx context.Context, actorID uuid.UUID, requestID uuid.UUID, details profile.Presentation) (*profile.Profile, error)
	ChangeVisibility(
		ctx context.Context,
		actorID uuid.UUID,
		candidateID uuid.UUID,
		expectedProfileVersion int64,
		visibility profile.Visibility,
		contacts profile.ContactVisibility,
	) (*profile.Profile, error)
	RemoveExperience(ctx context.Context, actorID uuid.UUID, candidateID uuid.UUID, expectedProfileVersion int64, id uuid.UUID, expectedVersion int64) (int64, error)
	UpdateEducation(
		ctx context.Context,
		actorID uuid.UUID,
		candidateID uuid.UUID,
		expectedProfileVersion int64,
		id uuid.UUID,
		expectedVersion int64,
		details education.Studies,
	) (application.EducationResult, error)
	UpdateExperience(
		ctx context.Context,
		actorID uuid.UUID,
		candidateID uuid.UUID,
		expectedProfileVersion int64,
		id uuid.UUID,
		expectedVersion int64,
		details experience.Employment,
	) (application.ExperienceResult, error)
	ReactivateProfile(ctx context.Context, actorID uuid.UUID, candidateID uuid.UUID, expectedProfileVersion int64) (*profile.Profile, error)
	AddExperience(
		ctx context.Context,
		actorID uuid.UUID,
		candidateID uuid.UUID,
		expectedProfileVersion int64,
		requestID uuid.UUID,
		details experience.Employment,
	) (application.ExperienceResult, error)
	RemoveEducation(ctx context.Context, actorID uuid.UUID, candidateID uuid.UUID, expectedProfileVersion int64, id uuid.UUID, expectedVersion int64) (int64, error)
	AddEducation(
		ctx context.Context,
		actorID uuid.UUID,
		candidateID uuid.UUID,
		expectedProfileVersion int64,
		requestID uuid.UUID,
		details education.Studies,
	) (application.EducationResult, error)
	ArchiveProfile(ctx context.Context, actorID uuid.UUID, candidateID uuid.UUID, expectedProfileVersion int64) (*profile.Profile, error)
	ChangeJobSearchStatus(ctx context.Context, actorID uuid.UUID, candidateID uuid.UUID, expectedProfileVersion int64, status profile.SearchStatus) (*profile.Profile, error)
	SetSkills(
		ctx context.Context,
		actorID uuid.UUID,
		candidateID uuid.UUID,
		expectedProfileVersion int64,
		expectedVersion int64,
		skills []skillset.Skill,
	) (application.SkillsResult, error)
}

type Handler struct {
	pb.UnimplementedCandidateProfileServiceServer
	service Service
}

func NewHandler(service Service) (*Handler, error) {
	if service == nil {
		return nil, errors.New("candidateprofile service is required")
	}

	return &Handler{service: service}, nil
}
