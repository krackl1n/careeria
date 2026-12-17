package readmodel

import (
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
)

type ConversationSummary struct {
	ID                  uuid.UUID
	Type                conversation.Type
	ContextID           uuid.UUID
	Status              conversation.Status
	Version             int64
	LastMessageSequence int64
	VisibleFromSequence int64
	LastReadSequence    int64
	ArchivedAt          time.Time
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

type ConversationCursor struct {
	UpdatedAt time.Time
	ID        uuid.UUID
}

type ConversationPage struct {
	Conversations []ConversationSummary
	Next          *ConversationCursor
}
