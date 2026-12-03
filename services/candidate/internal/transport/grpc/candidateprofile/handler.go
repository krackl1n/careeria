package candidateprofile

import (
	"context"
	"errors"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
)

type Service interface {
	UpdateProfile(ctx context.Context, in dto.UpdateProfile) (*profile.Profile, error)
	UpdatePreferences(ctx context.Context, in dto.UpdatePreferences) (dto.PreferencesResult, error)
	CreateProfile(ctx context.Context, in dto.CreateProfile) (*profile.Profile, error)
	ChangeVisibility(ctx context.Context, in dto.ChangeVisibility) (*profile.Profile, error)
	RemoveExperience(ctx context.Context, in dto.RemoveExperience) (int64, error)
	UpdateEducation(ctx context.Context, in dto.UpdateEducation) (dto.EducationResult, error)
	UpdateExperience(ctx context.Context, in dto.UpdateExperience) (dto.ExperienceResult, error)
	RestoreProfile(ctx context.Context, in dto.Target) (*profile.Profile, error)
	AddExperience(ctx context.Context, in dto.AddExperience) (dto.ExperienceResult, error)
	RemoveEducation(ctx context.Context, in dto.RemoveEducation) (int64, error)
	AddEducation(ctx context.Context, in dto.AddEducation) (dto.EducationResult, error)
	ArchiveProfile(ctx context.Context, in dto.Target) (*profile.Profile, error)
	ChangeJobSearchStatus(ctx context.Context, in dto.ChangeSearchStatus) (*profile.Profile, error)
	SetSkills(ctx context.Context, in dto.SetSkills) (dto.SkillsResult, error)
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
