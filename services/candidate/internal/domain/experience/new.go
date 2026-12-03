package experience

import (
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

func New(id, candidateID uuid.UUID, details Details, now time.Time) (*Experience, error) {
	return FromState(State{ID: id, CandidateID: candidateID, Details: details, Revision: value.NewRevision(now)})
}
