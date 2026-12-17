package template

import (
	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/template"
)

func toDomain(m row) (*domain.Template, error) {
	entity := &domain.Template{
		ID:                  m.ID,
		CompanyID:           m.CompanyID,
		Title:               m.Title,
		LastRevisionOrdinal: m.LastRevisionOrdinal,
		Version:             m.Version,
		CreatedAt:           m.CreatedAt.UTC(),
		UpdatedAt:           m.UpdatedAt.UTC(),
	}

	return entity, nil
}
