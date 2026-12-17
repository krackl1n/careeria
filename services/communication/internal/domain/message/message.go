package message

import (
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	"github.com/krackl1n/careeria/services/communication/internal/domain/attachment"
	"github.com/krackl1n/careeria/services/communication/internal/domain/policy"
)

type Message struct {
	ID               uuid.UUID
	ConversationID   uuid.UUID
	Sequence         int64
	SenderID         uuid.UUID
	ReplyToMessageID uuid.UUID
	Content          string
	Status           Status
	Attachments      []attachment.Attachment
	Version          int64
	CreatedAt        time.Time
	UpdatedAt        time.Time
	EditedAt         time.Time
	DeletedAt        time.Time
}

func New(
	id, conversationID, senderID uuid.UUID,
	sequence int64,
	text string,
	reply *Reference,
	files []attachment.Attachment,
	p policy.Messaging,
	now time.Time,
) (*Message, error) {
	if id == uuid.Nil || conversationID == uuid.Nil || senderID == uuid.Nil || sequence < 1 || now.IsZero() {
		return nil, fmt.Errorf("%w: message identity, sender, sequence and time are required", domain.ErrInvalid)
	}

	if err := p.RequireBody(text, len(files)); err != nil {
		return nil, err
	}

	replyID := uuid.Nil
	if reply != nil {
		if err := reply.Validate(); err != nil {
			return nil, err
		}

		if reply.ConversationID != conversationID || reply.ID == id || reply.Sequence >= sequence {
			return nil, fmt.Errorf("%w: reply must reference an earlier message of the same conversation", domain.ErrInvalid)
		}

		replyID = reply.ID
	}

	seen := map[uuid.UUID]bool{}
	attachmentIDs := map[uuid.UUID]bool{}
	bindingIDs := map[uuid.UUID]bool{}
	operations := map[uuid.UUID]bool{}
	var total int64
	for _, a := range files {
		if err := a.Validate(); err != nil {
			return nil, err
		}

		if a.MessageID != id || seen[a.FileID] || attachmentIDs[a.ID] || bindingIDs[a.BindingID] || operations[a.BindOperationID] || operations[a.ReleaseOperationID] || a.CreatedAt.After(now) {
			return nil, fmt.Errorf("%w: attachment scope, uniqueness or time differs", domain.ErrInvalid)
		}

		seen[a.FileID] = true
		attachmentIDs[a.ID] = true
		bindingIDs[a.BindingID] = true
		operations[a.BindOperationID] = true
		operations[a.ReleaseOperationID] = true
		if err := p.RequireMIME(a.MIMEType); err != nil {
			return nil, err
		}

		if a.SizeBytes > p.MaxAttachmentBytes-total {
			return nil, fmt.Errorf("%w: total attachment size exceeds policy", domain.ErrLimit)
		}

		total += a.SizeBytes
	}

	return &Message{
		ID:               id,
		ConversationID:   conversationID,
		SenderID:         senderID,
		Sequence:         sequence,
		Content:          text,
		Status:           Sent,
		ReplyToMessageID: replyID,
		Attachments:      append([]attachment.Attachment(nil), files...),
		Version:          1,
		CreatedAt:        now.UTC(),
		UpdatedAt:        now.UTC(),
	}, nil
}

func (m *Message) Reference() Reference {
	return Reference{ID: m.ID, ConversationID: m.ConversationID, Sequence: m.Sequence}
}

func (m *Message) ExpectVersion(expected int64) error {
	if expected < 1 || m.Version != expected {
		return fmt.Errorf("%w: message version differs", domain.ErrConflict)
	}

	return nil
}

func (m *Message) checkChange(expected int64, now time.Time) error {
	if err := m.ExpectVersion(expected); err != nil {
		return err
	}

	if now.IsZero() || now.Before(m.UpdatedAt) || m.Version == math.MaxInt64 {
		return fmt.Errorf("%w: invalid message change time or version", domain.ErrInvalid)
	}

	return nil
}

func (m *Message) RequireContent() error {
	if m.Status != Sent && m.Status != Edited {
		return fmt.Errorf("%w: message content was deleted", domain.ErrState)
	}

	return nil
}

func (m *Message) Edit(actorID uuid.UUID, expected int64, text string, p policy.Messaging, now time.Time) error {
	if actorID != m.SenderID || actorID == uuid.Nil {
		return fmt.Errorf("%w: only the sender may edit a message", domain.ErrForbidden)
	}

	if err := m.RequireContent(); err != nil {
		return err
	}

	if err := m.checkChange(expected, now); err != nil {
		return err
	}

	if err := p.RequireBody(text, len(m.Attachments)); err != nil {
		return err
	}

	if !now.Before(m.CreatedAt.Add(p.EditWindow)) {
		return domain.ErrEditExpired
	}

	m.Content = text
	m.Status = Edited
	m.EditedAt = now.UTC()
	m.UpdatedAt = now.UTC()
	m.Version++
	return nil
}

func (m *Message) SoftDelete(actorID uuid.UUID, expected int64, now time.Time) ([]attachment.Attachment, error) {
	if actorID != m.SenderID || actorID == uuid.Nil {
		return nil, fmt.Errorf("%w: only the sender may delete this message", domain.ErrForbidden)
	}

	if m.Status == SoftDeleted {
		return nil, nil
	}

	if err := m.RequireContent(); err != nil {
		return nil, err
	}

	if err := m.checkChange(expected, now); err != nil {
		return nil, err
	}

	detached := m.Attachments
	m.Attachments = nil
	m.Content = ""
	m.Status = SoftDeleted
	m.DeletedAt = now.UTC()
	m.UpdatedAt = now.UTC()
	m.Version++
	return detached, nil
}
