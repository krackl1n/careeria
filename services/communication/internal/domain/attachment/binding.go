package attachment

import (
	"fmt"
	"slices"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	"github.com/krackl1n/careeria/services/communication/internal/domain/policy"
)

type Binding struct {
	Attachment      Attachment
	OwnerIdentityID uuid.UUID
	Purpose         string
	Ready           bool
}

func (b Binding) RequireFor(senderID uuid.UUID, p policy.Messaging) error {
	if err := b.Attachment.Validate(); err != nil {
		return err
	}
	if senderID == uuid.Nil || b.OwnerIdentityID != senderID {
		return fmt.Errorf("%w: attachment belongs to another identity", domain.ErrForbidden)
	}
	if !b.Ready {
		return fmt.Errorf("%w: attachment file is not ready", domain.ErrState)
	}
	if !slices.Contains(p.AllowedFilePurposes, b.Purpose) {
		return fmt.Errorf("%w: file purpose is not allowed for messaging", domain.ErrInvalid)
	}
	return nil
}
