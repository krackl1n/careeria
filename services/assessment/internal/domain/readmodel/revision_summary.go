package readmodel

import (
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/assessmenttype"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
)

type RevisionSummary struct {
	ID             uuid.UUID
	TemplateID     uuid.UUID
	Ordinal        uint32
	AssessmentType assessmenttype.Type
	Status         revision.Status
	Version        int64
	CreatedAt      time.Time
}
