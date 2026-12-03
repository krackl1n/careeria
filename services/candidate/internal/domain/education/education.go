package education

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

type State struct {
	ID, CandidateID uuid.UUID
	Details         Details
	value.Revision
}
type Education struct{ state State }
