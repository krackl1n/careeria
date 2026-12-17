package template

import (
	domain "github.com/krackl1n/careeria/services/notification/internal/domain/template"
)

func toDomain(m row) *domain.Template {
	return &domain.Template{
		ID:        m.ID,
		Key:       m.Key,
		Status:    domain.Status(m.Status),
		Version:   m.Version,
		CreatedAt: m.CreatedAt.UTC(),
		UpdatedAt: m.UpdatedAt.UTC(),
	}
}
