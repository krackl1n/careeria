package readmodel

import (
	"github.com/krackl1n/careeria/services/assessment/internal/domain/session"
)

type AssignedAssessment struct {
	Session  *session.Session
	Overview Overview
}
