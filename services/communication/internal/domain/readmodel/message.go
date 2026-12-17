package readmodel

import (
	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/communication/internal/domain/message"
)

type ReactionSummary struct {
	Code        string
	Count       int64
	ReactedByMe bool
}

type Message struct {
	Message          *message.Message
	Reactions        []ReactionSummary
	ThreadReplyCount int64
}

type MessagePage struct {
	VisibleFromSequence int64
	Messages            []Message
	NextBeforeSequence  int64
	NextAfterSequence   int64
}

type ThreadPage struct {
	RootID            uuid.UUID
	Messages          []Message
	NextAfterSequence int64
}
