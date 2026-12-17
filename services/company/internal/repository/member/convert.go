package member

import (
	domain "github.com/krackl1n/careeria/services/company/internal/domain/member"
	"github.com/krackl1n/careeria/services/company/internal/domain/role"
)

func toDomain(m row) *domain.Member {
	return &domain.Member{
		ID:         m.ID,
		CompanyID:  m.CompanyID,
		IdentityID: m.IdentityID,
		Role:       role.Role(m.Role),
		Status:     domain.Status(m.Status),
		Version:    m.Version,
		CreatedAt:  m.CreatedAt.UTC(),
		UpdatedAt:  m.UpdatedAt.UTC(),
	}
}
