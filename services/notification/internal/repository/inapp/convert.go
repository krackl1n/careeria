package inapp

import (
	domain "github.com/krackl1n/careeria/services/notification/internal/domain/inapp"
)

func toDomain(m row) *domain.Notification {
	return &domain.Notification{
		ID:          m.ID,
		JobID:       m.JobID,
		RecipientID: m.RecipientID,
		Title:       m.Title,
		Body:        m.Body,
		CreatedAt:   m.CreatedAt.UTC(),
	}
}
