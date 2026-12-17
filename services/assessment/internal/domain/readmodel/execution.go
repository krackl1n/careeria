package readmodel

import (
	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
)

type Execution struct {
	Submission      *submission.Submission
	TestSuiteFileID uuid.UUID
}
