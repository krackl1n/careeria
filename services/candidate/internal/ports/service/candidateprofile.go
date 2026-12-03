package service

import (
	"context"

	"github.com/krackl1n/careeria/services/candidate/internal/domain/command"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
)

type CandidateProfile interface {
	UpdateProfile(ctx context.Context, in command.UpdateProfile) (*profile.Profile, error)
	UpdatePreferences(ctx context.Context, in command.UpdatePreferences) (command.PreferencesResult, error)
	CreateProfile(ctx context.Context, in command.CreateProfile) (*profile.Profile, error)
	ChangeVisibility(ctx context.Context, in command.ChangeVisibility) (*profile.Profile, error)
	RemoveExperience(ctx context.Context, in command.RemoveExperience) (int64, error)
	UpdateEducation(ctx context.Context, in command.UpdateEducation) (command.EducationResult, error)
	UpdateExperience(ctx context.Context, in command.UpdateExperience) (command.ExperienceResult, error)
	RestoreProfile(ctx context.Context, in command.Target) (*profile.Profile, error)
	AddExperience(ctx context.Context, in command.AddExperience) (command.ExperienceResult, error)
	RemoveEducation(ctx context.Context, in command.RemoveEducation) (int64, error)
	AddEducation(ctx context.Context, in command.AddEducation) (command.EducationResult, error)
	ArchiveProfile(ctx context.Context, in command.Target) (*profile.Profile, error)
	ChangeJobSearchStatus(ctx context.Context, in command.ChangeSearchStatus) (*profile.Profile, error)
	SetSkills(ctx context.Context, in command.SetSkills) (command.SkillsResult, error)
}
