package dto

import (
	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/vacancy/internal/domain/vacancy"
)

type CreateDraftInput struct {
	RequestID uuid.UUID
	CompanyID uuid.UUID

	AuthorID uuid.UUID
	Details  domain.JobDescription
}

type Field[T any] struct {
	Set   bool
	Value T
}

type DetailsPatch struct {
	Title              Field[string]
	Description        Field[string]
	WorkFormat         Field[domain.WorkFormat]
	Location           Field[*string]
	RequiredExperience Field[*string]
	EmploymentType     Field[*string]
	Compensation       Field[*domain.Compensation]
	Skills             Field[[]domain.SkillRequirement]
}
