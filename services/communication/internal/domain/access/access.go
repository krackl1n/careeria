package access

import (
	"fmt"
	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	"github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
)

type Action string

const (
	CreateDirect        Action = "create_direct_conversation"
	CreateContext       Action = "create_context_conversation"
	ReadConversation    Action = "read_conversation"
	ListConversations   Action = "list_conversations"
	AddParticipant      Action = "add_participant"
	RemoveParticipant   Action = "remove_participant"
	ArchiveConversation Action = "archive_conversation"
	CloseConversation   Action = "close_conversation"
	SendMessage         Action = "send_message"
	EditMessage         Action = "edit_message"
	DeleteMessage       Action = "delete_message"
	MarkRead            Action = "mark_read"
	React               Action = "react"
	DownloadAttachment  Action = "download_attachment"
)

type Resource struct {
	ConversationID uuid.UUID
	Type           conversation.Type
	ContextID      uuid.UUID
	PeerID         uuid.UUID
}

func RequireIdentity(id uuid.UUID) error {
	if id == uuid.Nil {
		return fmt.Errorf("%w: trusted identity is required", domain.ErrForbidden)
	}
	return nil
}
