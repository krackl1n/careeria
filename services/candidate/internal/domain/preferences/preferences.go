package preferences

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

type State struct {
	CandidateID uuid.UUID
	Details     Details
	value.Revision
}
type Preferences struct{ state State }
