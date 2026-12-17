package inapp

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain"
	"github.com/krackl1n/careeria/services/notification/internal/domain/content"
)

type Notification struct {
	ID          uuid.UUID
	JobID       uuid.UUID
	RecipientID uuid.UUID
	Title       string
	Body        string
	CreatedAt   time.Time
}

func New(id, jobID, recipientID uuid.UUID, message content.Message, now time.Time) (*Notification, error) {
	if id == uuid.Nil || jobID == uuid.Nil || recipientID == uuid.Nil || now.IsZero() {
		return nil, fmt.Errorf("%w: invalid inbox notification", domain.ErrInvalid)
	}
	if err := message.Validate(); err != nil {
		return nil, err
	}
	return &Notification{ID: id, JobID: jobID, RecipientID: recipientID, Title: message.Subject, Body: message.Body, CreatedAt: now.UTC()}, nil
}
