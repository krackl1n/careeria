package profile

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

type State struct {
	ID, IdentityID    uuid.UUID
	Details           Details
	Lifecycle         Lifecycle
	SearchStatus      SearchStatus
	Visibility        Visibility
	ContactVisibility ContactVisibility
	value.Revision
}
type Profile struct{ state State }
