package job

import (
	"encoding/json"
	"fmt"

	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/notification/internal/domain/content"
	domain "github.com/krackl1n/careeria/services/notification/internal/domain/job"
	"github.com/krackl1n/careeria/services/notification/internal/repository"
)

func toDomain(m row) (*domain.Job, error) {
	var parameters content.Parameters
	if err := json.Unmarshal(m.Parameters, &parameters); err != nil {
		return nil, fmt.Errorf("decode stored notification parameters: %w", repository.ErrInvalid)
	}
	var message *content.Message
	if m.Body.Valid {
		message = &content.Message{Subject: m.Subject.String, Body: m.Body.String}
	}
	return &domain.Job{
		Parameters:    parameters,
		Rendered:      message,
		ID:            m.ID,
		CreatedBy:     postgres.UUIDValue(m.CreatedBy),
		RecipientID:   m.RecipientID,
		RevisionID:    m.RevisionID,
		Status:        domain.Status(m.Status),
		ScheduledAt:   m.ScheduledAt.UTC(),
		NextAttemptAt: m.NextAttemptAt.Time.UTC(),
		AttemptCount:  m.AttemptCount,
		LeaseToken:    postgres.UUIDValue(m.LeaseToken),
		LeaseUntil:    m.LeaseUntil.Time.UTC(),
		Version:       m.Version,
		CreatedAt:     m.CreatedAt.UTC(),
		UpdatedAt:     m.UpdatedAt.UTC(),
	}, nil
}
