package message

import (
	"fmt"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
)

type Reference struct {
	ID             uuid.UUID
	ConversationID uuid.UUID
	Sequence       int64
}

func (r Reference) Validate() error {
	if r.ID == uuid.Nil || r.ConversationID == uuid.Nil || r.Sequence < 1 {
		return fmt.Errorf("%w: existing message reference is required", domain.ErrInvalid)
	}

	return nil
}
