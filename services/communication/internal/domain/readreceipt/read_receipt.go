package readreceipt

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	"github.com/krackl1n/careeria/services/communication/internal/domain/message"
)

type ReadReceipt struct {
	ConversationID   uuid.UUID
	IdentityID       uuid.UUID
	LastReadSequence int64
	UpdatedAt        time.Time
}

func New(conversationID, identityID uuid.UUID, now time.Time) (*ReadReceipt, error) {
	if conversationID == uuid.Nil || identityID == uuid.Nil || now.IsZero() {
		return nil, fmt.Errorf("%w: receipt participant, conversation and time are required", domain.ErrInvalid)
	}

	return &ReadReceipt{ConversationID: conversationID, IdentityID: identityID, UpdatedAt: now.UTC()}, nil
}

func (r *ReadReceipt) Advance(target message.Reference, visibleFrom int64, now time.Time) (bool, error) {
	if err := target.Validate(); err != nil {
		return false, err
	}

	if target.ConversationID != r.ConversationID {
		return false, fmt.Errorf("%w: read target belongs to another conversation", domain.ErrInvalid)
	}

	if visibleFrom < 1 || target.Sequence < visibleFrom {
		return false, domain.ErrBeforeMembership
	}

	if now.IsZero() || now.Before(r.UpdatedAt) {
		return false, fmt.Errorf("%w: invalid read receipt time", domain.ErrInvalid)
	}

	if target.Sequence <= r.LastReadSequence {
		return false, nil
	}

	r.LastReadSequence = target.Sequence
	r.UpdatedAt = now.UTC()
	return true, nil
}
