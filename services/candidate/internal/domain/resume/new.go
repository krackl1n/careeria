package resume

import (
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

func New(id, candidateID uuid.UUID, title, language string, now time.Time) (*Resume, error) {
	return FromState(State{ID: id, CandidateID: candidateID, Title: title, Language: language, Lifecycle: Active, Revision: value.NewRevision(now)})
}
