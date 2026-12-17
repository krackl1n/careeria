package readmodel

import "github.com/krackl1n/careeria/services/assessment/internal/domain/session"

type SessionDetails struct {
	Session  *session.Session
	Tasks    []Task
	Overview Overview
}
