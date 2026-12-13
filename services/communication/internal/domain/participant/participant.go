package participant

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
)

type Participant struct {
	ConversationID      uuid.UUID
	IdentityID          uuid.UUID
	Role                Role
	Status              Status
	VisibleFromSequence int64
	JoinedAt            time.Time
	RemovedAt           time.Time
	ArchivedAt          time.Time
	IsMuted             bool
}

func New(conversationID, identityID uuid.UUID, role Role, visibleFrom int64, now time.Time) (Participant, error) {
	if conversationID == uuid.Nil || identityID == uuid.Nil || !role.Valid() || visibleFrom < 1 || now.IsZero() {
		return Participant{}, fmt.Errorf("%w: participant identity, role, visibility boundary and time are required", domain.ErrInvalid)
	}

	return Participant{
		ConversationID:      conversationID,
		IdentityID:          identityID,
		Role:                role,
		Status:              Active,
		VisibleFromSequence: visibleFrom,
		JoinedAt:            now.UTC(),
	}, nil
}

func (p Participant) RequireActive() error {
	if p.Status != Active {
		return fmt.Errorf("%w: participant is not active", domain.ErrForbidden)
	}

	return nil
}

func (p Participant) RequireSequence(sequence int64) error {
	if err := p.RequireActive(); err != nil {
		return err
	}

	if sequence < p.VisibleFromSequence {
		return fmt.Errorf("%w: sequence %d precedes %d", domain.ErrBeforeMembership, sequence, p.VisibleFromSequence)
	}

	return nil
}

func (p *Participant) Remove(now time.Time) error {
	if err := p.RequireActive(); err != nil {
		return err
	}

	if now.IsZero() || now.Before(p.JoinedAt) {
		return fmt.Errorf("%w: invalid removal time", domain.ErrInvalid)
	}

	p.Status = Removed
	p.RemovedAt = now.UTC()
	return nil
}

func (p *Participant) Archive(now time.Time) (bool, error) {
	if err := p.RequireActive(); err != nil {
		return false, err
	}

	if now.IsZero() || now.Before(p.JoinedAt) {
		return false, fmt.Errorf("%w: invalid personal archive time", domain.ErrInvalid)
	}

	if !p.ArchivedAt.IsZero() {
		return false, nil
	}

	p.ArchivedAt = now.UTC()
	return true, nil
}

func (p *Participant) Unarchive() (bool, error) {
	if err := p.RequireActive(); err != nil {
		return false, err
	}

	if p.ArchivedAt.IsZero() {
		return false, nil
	}

	p.ArchivedAt = time.Time{}
	return true, nil
}
