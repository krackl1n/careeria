package readmodel

import "github.com/google/uuid"

type RetainedFile struct {
	FileID          uuid.UUID
	BindingID       uuid.UUID
	OwnerIdentityID uuid.UUID
	SHA256          string
}
