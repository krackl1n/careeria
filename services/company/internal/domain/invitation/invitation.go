package invitation

import (
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	"github.com/krackl1n/careeria/services/company/internal/domain/company"
	"github.com/krackl1n/careeria/services/company/internal/domain/role"
)

type Invitation struct {
	ID                uuid.UUID
	CompanyID         uuid.UUID
	InviteeIdentityID uuid.UUID
	ProposedRole      role.Role
	Status            Status
	InvitedBy         uuid.UUID
	ExpiresAt         time.Time
	AcceptedAt        time.Time
	Version           int64
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func New(
	id uuid.UUID,
	current *company.Company,
	inviteeID, invitedBy uuid.UUID,
	proposedRole role.Role,
	expiresAt, now time.Time,
) (*Invitation, error) {
	if id == uuid.Nil || current == nil || current.ID == uuid.Nil || inviteeID == uuid.Nil || invitedBy == uuid.Nil || now.IsZero() {
		return nil, fmt.Errorf("%w: invitation requires identifiers and creation time", domain.ErrInvalid)
	}

	if err := current.RequireActive(); err != nil {
		return nil, err
	}

	if now.Before(current.UpdatedAt) {
		return nil, fmt.Errorf("%w: invitation cannot precede current company data", domain.ErrInvalid)
	}

	if !proposedRole.Valid() {
		return nil, fmt.Errorf("%w: unknown invitation role", domain.ErrInvalid)
	}

	if proposedRole == role.Owner {
		return nil, fmt.Errorf("%w: invitations cannot grant ownership", domain.ErrOwnershipGrantRequired)
	}

	if !expiresAt.After(now) {
		return nil, fmt.Errorf("%w: invitation must expire after creation", domain.ErrInvalid)
	}

	return &Invitation{
		ID:                id,
		CompanyID:         current.ID,
		InviteeIdentityID: inviteeID,
		ProposedRole:      proposedRole,
		Status:            Pending,
		InvitedBy:         invitedBy,
		ExpiresAt:         expiresAt.UTC(),
		Version:           1,
		CreatedAt:         now.UTC(),
		UpdatedAt:         now.UTC(),
	}, nil
}

func (i *Invitation) Accept(actorID uuid.UUID, current *company.Company, now time.Time) error {
	if actorID == uuid.Nil || actorID != i.InviteeIdentityID {
		return fmt.Errorf("%w: invitation belongs to another identity", domain.ErrForbidden)
	}

	if current == nil || current.ID != i.CompanyID {
		return fmt.Errorf("%w: invitation belongs to another company", domain.ErrInvalid)
	}

	if i.Status == Accepted {
		return nil
	}

	if err := current.RequireActive(); err != nil {
		return err
	}

	if now.Before(current.UpdatedAt) {
		return fmt.Errorf("%w: acceptance cannot precede current company data", domain.ErrInvalid)
	}

	if err := i.checkChange(now); err != nil {
		return err
	}

	if i.Status != Pending {
		return fmt.Errorf("%w: only pending invitations can be accepted", domain.ErrState)
	}

	if !now.Before(i.ExpiresAt) {
		return domain.ErrExpired
	}
	i.Status = Accepted
	i.AcceptedAt = now.UTC()
	i.Version++
	i.UpdatedAt = now.UTC()
	return nil
}

func (i *Invitation) Revoke(now time.Time) error {
	if err := i.checkChange(now); err != nil {
		return err
	}

	if i.Status != Pending {
		return fmt.Errorf("%w: only pending invitations can be revoked", domain.ErrState)
	}
	i.Status = Revoked
	i.Version++
	i.UpdatedAt = now.UTC()
	return nil
}

func (i *Invitation) Expire(now time.Time) error {
	if i.Status == Expired {
		return nil
	}

	if err := i.checkChange(now); err != nil {
		return err
	}

	if i.Status != Pending {
		return fmt.Errorf("%w: only pending invitations can expire", domain.ErrState)
	}

	if now.Before(i.ExpiresAt) {
		return domain.ErrNotExpired
	}
	i.Status = Expired
	i.Version++
	i.UpdatedAt = now.UTC()
	return nil
}

func (i *Invitation) ExpectVersion(expected int64) error {
	if expected < 1 || i.Version != expected {
		return fmt.Errorf("%w: expected %d, actual %d", domain.ErrVersionConflict, expected, i.Version)
	}

	return nil
}

func (i *Invitation) checkChange(now time.Time) error {
	if now.IsZero() || now.Before(i.UpdatedAt) || i.Version < 1 || i.Version == math.MaxInt64 {
		return fmt.Errorf("%w: invalid invitation modification time or version", domain.ErrInvalid)
	}

	return nil
}
