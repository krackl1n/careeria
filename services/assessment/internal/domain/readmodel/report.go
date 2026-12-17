package readmodel

import (
	"github.com/krackl1n/careeria/services/assessment/internal/domain/grading"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/review"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/session"
)

type Report struct {
	Session       *session.Session
	ScoringPolicy grading.Policy
	Tasks         []Task
	Submissions   []SubmissionResult
	Reviews       []*review.Review
	Overview      Overview
	Next          *TimeCursor
}
