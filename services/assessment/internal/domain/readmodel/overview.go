package readmodel

import (
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/assessmenttype"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/score"
)

type Overview struct {
	TemplateID       uuid.UUID
	Title            string
	AssessmentType   assessmenttype.Type
	TimeLimit        time.Duration
	PassingThreshold score.Percentage
}
