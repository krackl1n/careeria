package invitation

import (
	domain "github.com/krackl1n/careeria/services/company/internal/domain/invitation"
	"github.com/krackl1n/careeria/services/company/internal/domain/role"
)

func toDomain(m row) *domain.Invitation {
	return &domain.Invitation{
		ID:                m.ID,
		CompanyID:         m.CompanyID,
		InviteeIdentityID: m.InviteeIdentityID,
		ProposedRole:      role.Role(m.ProposedRole),
		Status:            domain.Status(m.Status),
		InvitedBy:         m.InvitedBy,
		ExpiresAt:         m.ExpiresAt.UTC(),
		AcceptedAt:        m.AcceptedAt.Time.UTC(),
		Version:           m.Version,
		CreatedAt:         m.CreatedAt.UTC(),
		UpdatedAt:         m.UpdatedAt.UTC(),
	}
}
