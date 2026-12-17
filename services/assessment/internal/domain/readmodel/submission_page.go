package readmodel

import (
	"github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
)

type SubmissionPage struct {
	Submissions []*submission.Submission
	Next        *TimeCursor
}
