package revision

import (
	"github.com/krackl1n/careeria/services/notification/internal/domain/channel"
	domain "github.com/krackl1n/careeria/services/notification/internal/domain/revision"
)

func toDomain(m row) *domain.Revision {
	return &domain.Revision{
		ID:              m.ID,
		TemplateID:      m.TemplateID,
		Number:          m.Number,
		Channel:         channel.Channel(m.Channel),
		Locale:          m.Locale,
		SubjectTemplate: m.SubjectTemplate.String,
		BodyTemplate:    m.BodyTemplate,
		Status:          domain.Status(m.Status),
		Version:         m.Version,
		CreatedAt:       m.CreatedAt.UTC(),
	}
}
