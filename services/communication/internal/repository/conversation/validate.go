package conversation

import (
	"fmt"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
)

func validate(e *domain.Conversation) error {
	seen := map[uuid.UUID]bool{}
	for _, p := range e.Participants {
		if p.ConversationID != e.ID || seen[p.IdentityID] {
			return fmt.Errorf("conversation participants: %w", repository.ErrInvalid)
		}

		seen[p.IdentityID] = true
	}

	if e.Type == domain.Direct {
		if e.DirectPair == nil || len(e.Participants) != 2 || !seen[e.DirectPair.Low] || !seen[e.DirectPair.High] {
			return fmt.Errorf("direct composition: %w", repository.ErrInvalid)
		}
	} else if e.DirectPair != nil {
		return fmt.Errorf("contextual direct pair: %w", repository.ErrInvalid)
	}

	return nil
}
