package message

import (
	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/communication/internal/domain/attachment"
	domain "github.com/krackl1n/careeria/services/communication/internal/domain/message"
)

func toDomain(m row) *domain.Message {
	e := &domain.Message{
		ID:               m.ID,
		ConversationID:   m.ConversationID,
		Sequence:         m.Sequence,
		SenderID:         m.SenderID,
		ReplyToMessageID: uuid.UUID(m.ReplyToMessageID.Bytes),
		Content:          m.Content.String,
		Status:           domain.Status(m.Status),
		Version:          m.Version,
		CreatedAt:        m.CreatedAt.UTC(),
		UpdatedAt:        m.UpdatedAt.UTC(),
		EditedAt:         m.EditedAt.Time.UTC(),
		DeletedAt:        m.DeletedAt.Time.UTC(),
	}

	return e
}

func appendChild(e *domain.Message, c childRow) {
	if !c.ID.Valid {
		return
	}

	e.Attachments = append(
		e.Attachments,
		attachment.Attachment{
			ID:                 uuid.UUID(c.ID.Bytes),
			MessageID:          e.ID,
			FileID:             uuid.UUID(c.FileID.Bytes),
			BindingID:          uuid.UUID(c.BindingID.Bytes),
			BindOperationID:    uuid.UUID(c.BindOperationID.Bytes),
			ReleaseOperationID: uuid.UUID(c.ReleaseOperationID.Bytes),
			FileName:           c.FileName.String,
			SizeBytes:          c.SizeBytes.Int64,
			MIMEType:           c.MIMEType.String,
			CreatedAt:          c.CreatedAt.Time.UTC(),
		},
	)
}
