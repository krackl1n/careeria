package resumepreference

import (
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

func New(candidateID uuid.UUID, now time.Time) (*Preference, error) {
	return FromState(State{CandidateID: candidateID, Revision: value.NewRevision(now)})
}
