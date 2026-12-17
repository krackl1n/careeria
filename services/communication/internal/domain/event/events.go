package event

import (
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
)

type ConversationCreated struct {
	EventID          uuid.UUID
	ConversationID   uuid.UUID
	ConversationType conversation.Type
	ContextID        uuid.UUID
	ParticipantIDs   []uuid.UUID
	Version          int64
	OccurredAt       time.Time
}

type ParticipantAdded struct {
	EventID             uuid.UUID
	ConversationID      uuid.UUID
	IdentityID          uuid.UUID
	VisibleFromSequence int64
	Version             int64
	OccurredAt          time.Time
}

type ParticipantRemoved struct {
	EventID        uuid.UUID
	ConversationID uuid.UUID
	IdentityID     uuid.UUID
	Version        int64
	OccurredAt     time.Time
}

type ConversationReadOnly struct {
	EventID        uuid.UUID
	ConversationID uuid.UUID
	Version        int64
	OccurredAt     time.Time
}

type ConversationArchivedForParticipant struct {
	EventID        uuid.UUID
	ConversationID uuid.UUID
	IdentityID     uuid.UUID
	Archived       bool
	Version        int64
	OccurredAt     time.Time
}

type MessageSent struct {
	EventID        uuid.UUID
	ConversationID uuid.UUID
	MessageID      uuid.UUID
	SenderID       uuid.UUID
	Sequence       int64
	Version        int64
	OccurredAt     time.Time
}

type MessageEdited struct {
	EventID        uuid.UUID
	ConversationID uuid.UUID
	MessageID      uuid.UUID
	Sequence       int64
	Version        int64
	OccurredAt     time.Time
}

type MessageDeleted struct {
	EventID        uuid.UUID
	ConversationID uuid.UUID
	MessageID      uuid.UUID
	Sequence       int64
	Version        int64
	OccurredAt     time.Time
}

type MessagesRead struct {
	EventID          uuid.UUID
	ConversationID   uuid.UUID
	IdentityID       uuid.UUID
	LastReadSequence int64
	OccurredAt       time.Time
}

type MessageReactionChanged struct {
	ConversationVersion int64
	EventID             uuid.UUID
	ConversationID      uuid.UUID
	MessageID           uuid.UUID
	IdentityID          uuid.UUID
	EmojiCode           string
	Added               bool
	OccurredAt          time.Time
}
