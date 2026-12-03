package profile

import (
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

func New(id, identityID uuid.UUID, details Details, now time.Time) (*Profile, error) {
	return FromState(State{ID: id, IdentityID: identityID, Details: details, Lifecycle: Active, SearchStatus: NotLooking, Visibility: Private, ContactVisibility: Hidden, Revision: value.NewRevision(now)})
}
