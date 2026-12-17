package policy

import (
	"fmt"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
)

type Conversation struct{ MaxParticipants int }

func (p Conversation) Validate() error {
	if p.MaxParticipants < 2 {
		return fmt.Errorf("%w: conversation limit must admit two participants", domain.ErrInvalid)
	}

	return nil
}
