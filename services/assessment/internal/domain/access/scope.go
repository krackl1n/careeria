package access

import "github.com/google/uuid"

type Scope struct {
	CompanyID     uuid.UUID
	TemplateID    uuid.UUID
	RevisionID    uuid.UUID
	SessionID     uuid.UUID
	CandidateID   uuid.UUID
	ApplicationID uuid.UUID
}
