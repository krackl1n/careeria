package member

import (
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/company/internal/domain"
	"github.com/krackl1n/careeria/services/company/internal/domain/role"
)

type Member struct {
	ID         uuid.UUID
	CompanyID  uuid.UUID
	IdentityID uuid.UUID
	Role       role.Role
	Status     Status
	Version    int64
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func New(id, companyID, identityID uuid.UUID, assignedRole role.Role, now time.Time) (*Member, error) {
	if id == uuid.Nil || companyID == uuid.Nil || identityID == uuid.Nil || !assignedRole.Valid() || now.IsZero() {
		return nil, fmt.Errorf("%w: membership requires identifiers, role and creation time", domain.ErrInvalid)
	}

	return &Member{
		ID:         id,
		CompanyID:  companyID,
		IdentityID: identityID,
		Role:       assignedRole,
		Status:     Active,
		Version:    1,
		CreatedAt:  now.UTC(),
		UpdatedAt:  now.UTC(),
	}, nil
}

func (m *Member) ChangeRole(next role.Role, activeOwners int, now time.Time) error {
	if err := m.checkChange(now); err != nil {
		return err
	}

	if m.Status != Active {
		return fmt.Errorf("%w: only active members can change role", domain.ErrState)
	}

	if !next.Valid() {
		return fmt.Errorf("%w: unknown member role", domain.ErrInvalid)
	}

	if next == role.Owner {
		return fmt.Errorf("%w: use GrantOwnership", domain.ErrOwnershipGrantRequired)
	}

	if next == m.Role {
		return fmt.Errorf("%w: role is unchanged", domain.ErrState)
	}

	if err := m.canRelinquishOwnership(activeOwners); err != nil {
		return err
	}
	m.Role = next
	m.Version++
	m.UpdatedAt = now.UTC()
	return nil
}

func (m *Member) GrantOwnership(now time.Time) error {
	if err := m.checkChange(now); err != nil {
		return err
	}

	if m.Status != Active || m.Role == role.Owner {
		return fmt.Errorf("%w: ownership requires an active non-owner member", domain.ErrState)
	}
	m.Role = role.Owner
	m.Version++
	m.UpdatedAt = now.UTC()
	return nil
}

func (m *Member) Suspend(activeOwners int, now time.Time) error {
	if err := m.checkChange(now); err != nil {
		return err
	}

	if m.Status != Active {
		return fmt.Errorf("%w: only active members can be suspended", domain.ErrState)
	}

	if err := m.canRelinquishOwnership(activeOwners); err != nil {
		return err
	}
	m.Status = Suspended
	m.Version++
	m.UpdatedAt = now.UTC()
	return nil
}

func (m *Member) Reinstate(now time.Time) error {
	if err := m.checkChange(now); err != nil {
		return err
	}

	if m.Status != Suspended {
		return fmt.Errorf("%w: only suspended members can be reinstated", domain.ErrState)
	}
	m.Status = Active
	m.Version++
	m.UpdatedAt = now.UTC()
	return nil
}

func (m *Member) Remove(activeOwners int, now time.Time) error {
	if err := m.checkChange(now); err != nil {
		return err
	}

	if m.Status != Active && m.Status != Suspended {
		return fmt.Errorf("%w: membership is already removed", domain.ErrState)
	}

	if err := m.canRelinquishOwnership(activeOwners); err != nil {
		return err
	}
	m.Status = Removed
	m.Version++
	m.UpdatedAt = now.UTC()
	return nil
}

func (m *Member) Leave(actorID uuid.UUID, activeOwners int, now time.Time) error {
	if actorID == uuid.Nil || actorID != m.IdentityID {
		return fmt.Errorf("%w: only the member can leave their company", domain.ErrForbidden)
	}

	return m.Remove(activeOwners, now)
}

func (m *Member) Rejoin(assignedRole role.Role, now time.Time) error {
	if err := m.checkChange(now); err != nil {
		return err
	}

	if m.Status != Removed {
		return fmt.Errorf("%w: only removed membership can rejoin through an invitation", domain.ErrState)
	}

	if !assignedRole.CanBeInvited() {
		return fmt.Errorf("%w: invitation role cannot grant ownership", domain.ErrInvalid)
	}
	m.Status = Active
	m.Role = assignedRole
	m.Version++
	m.UpdatedAt = now.UTC()
	return nil
}

func (m *Member) ExpectVersion(expected int64) error {
	if expected < 1 || m.Version != expected {
		return fmt.Errorf("%w: expected %d, actual %d", domain.ErrVersionConflict, expected, m.Version)
	}

	return nil
}

func (m *Member) canRelinquishOwnership(activeOwners int) error {
	if activeOwners < 0 {
		return fmt.Errorf("%w: active owner count cannot be negative", domain.ErrInvalid)
	}

	if m.Status == Active && m.Role == role.Owner && activeOwners <= 1 {
		return domain.ErrLastOwner
	}

	return nil
}

func (m *Member) checkChange(now time.Time) error {
	if now.IsZero() || now.Before(m.UpdatedAt) || m.Version < 1 || m.Version == math.MaxInt64 {
		return fmt.Errorf("%w: invalid membership modification time or version", domain.ErrInvalid)
	}

	return nil
}

func (m *Member) RequireActiveRole(expected role.Role) error {
	if m == nil || m.Status != Active || !expected.Valid() || m.Role != expected {
		return fmt.Errorf("%w: local membership is inactive or its role has changed", domain.ErrForbidden)
	}

	return nil
}

func (m *Member) RequireInvitation() error {
	if m == nil || m.Status != Removed {
		return fmt.Errorf("%w: only removed membership can receive a new invitation", domain.ErrState)
	}

	return nil
}
