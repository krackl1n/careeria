package sendoperation

import (
	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/communication/internal/domain/attachment"
	"github.com/krackl1n/careeria/services/communication/internal/domain/reservation"
	domain "github.com/krackl1n/careeria/services/communication/internal/domain/sendoperation"
)

func toDomain(m row) *domain.Operation {
	e := &domain.Operation{
		ID:               m.ID,
		ConversationID:   m.ConversationID,
		SenderID:         m.SenderID,
		MessageID:        m.MessageID,
		RequestHash:      m.RequestHash,
		Content:          m.Content.String,
		ReplyToMessageID: uuid.UUID(m.ReplyToMessageID.Bytes),
		Status:           domain.Status(m.Status),
		FailureCode:      m.FailureCode.String,
		MessageSequence:  m.MessageSequence.Int64,
		Version:          m.Version,
		CreatedAt:        m.CreatedAt.UTC(),
		UpdatedAt:        m.UpdatedAt.UTC(),
	}

	return e
}

func appendChild(e *domain.Operation, c childRow) {
	if !c.FileID.Valid {
		return
	}

	r := reservation.Reservation{
		AttachmentID:       uuid.UUID(c.AttachmentID.Bytes),
		FileID:             uuid.UUID(c.FileID.Bytes),
		BindOperationID:    uuid.UUID(c.BindOperationID.Bytes),
		ReleaseOperationID: uuid.UUID(c.ReleaseOperationID.Bytes),
		Status:             reservation.Status(c.Status.String),
	}

	if c.BindingID.Valid {
		r.Confirmed = &attachment.Attachment{
			ID:                 r.AttachmentID,
			MessageID:          e.MessageID,
			FileID:             r.FileID,
			BindingID:          uuid.UUID(c.BindingID.Bytes),
			BindOperationID:    r.BindOperationID,
			ReleaseOperationID: r.ReleaseOperationID,
			FileName:           c.FileName.String,
			SizeBytes:          c.SizeBytes.Int64,
			MIMEType:           c.MIMEType.String,
			CreatedAt:          c.ConfirmedAt.Time.UTC(),
		}
	}

	e.Reservations = append(e.Reservations, r)
}

func optionalText(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}
