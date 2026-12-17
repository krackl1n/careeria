package reaction

import (
	"fmt"
	"regexp"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	"github.com/krackl1n/careeria/services/communication/internal/domain/policy"
)

var validCode = regexp.MustCompile(`^[A-Z][A-Z0-9_]{0,63}$`)

type Reaction struct {
	MessageID  uuid.UUID
	IdentityID uuid.UUID
	Code       string
	CreatedAt  time.Time
}

func New(messageID, identityID uuid.UUID, code string, p policy.Messaging, now time.Time) (*Reaction, error) {
	if messageID == uuid.Nil || identityID == uuid.Nil || !validCode.MatchString(code) || now.IsZero() {
		return nil, fmt.Errorf("%w: reaction requires message, identity, code and time", domain.ErrInvalid)
	}

	if err := p.RequireEmoji(code); err != nil {
		return nil, err
	}

	return &Reaction{MessageID: messageID, IdentityID: identityID, Code: code, CreatedAt: now.UTC()}, nil
}

func (r *Reaction) RequireOwner(actorID uuid.UUID) error {
	if actorID == uuid.Nil || actorID != r.IdentityID {
		return fmt.Errorf("%w: reaction belongs to another participant", domain.ErrForbidden)
	}

	return nil
}
