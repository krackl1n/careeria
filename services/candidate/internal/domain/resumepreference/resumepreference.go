package resumepreference

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

type State struct {
	CandidateID     uuid.UUID
	PrimaryResumeID *uuid.UUID
	value.Revision
}
type Preference struct{ state State }
