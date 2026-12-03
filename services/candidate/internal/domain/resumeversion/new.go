package resumeversion

import (
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

func New(id, resumeID, operationID uuid.UUID, ordinal int32, requestHash, filename string, now time.Time) (*Version, error) {
	return FromState(State{ID: id, ResumeID: resumeID, OperationID: operationID, Ordinal: ordinal, RequestHash: requestHash, OriginalFilename: filename, Status: Uploading, Revision: value.NewRevision(now)})
}
