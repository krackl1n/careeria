package resumeversion

import (
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

type State struct {
	ID, ResumeID, OperationID     uuid.UUID
	Ordinal                       int32
	RequestHash, OriginalFilename string
	FileID                        *uuid.UUID
	Status                        Status
	Verified                      *Metadata
	ReadyAt                       *time.Time
	value.Revision
}
type Version struct{ state State }
