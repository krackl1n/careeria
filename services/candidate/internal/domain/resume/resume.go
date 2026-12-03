package resume

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

type State struct {
	ID, CandidateID uuid.UUID
	Title, Language string
	Lifecycle       Lifecycle
	ActiveVersionID *uuid.UUID
	value.Revision
}
type Resume struct{ state State }
