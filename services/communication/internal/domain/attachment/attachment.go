package attachment

import (
	"fmt"
	"mime"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
)

type Attachment struct {
	ID                 uuid.UUID
	MessageID          uuid.UUID
	FileID             uuid.UUID
	BindingID          uuid.UUID
	BindOperationID    uuid.UUID
	ReleaseOperationID uuid.UUID
	FileName           string
	SizeBytes          int64
	MIMEType           string
	CreatedAt          time.Time
}

func New(
	id, messageID, fileID, bindingID, bindOperationID, releaseOperationID uuid.UUID,
	name, mimeType string,
	size int64,
	now time.Time,
) (Attachment, error) {
	a := Attachment{
		ID:                 id,
		MessageID:          messageID,
		FileID:             fileID,
		BindingID:          bindingID,
		BindOperationID:    bindOperationID,
		ReleaseOperationID: releaseOperationID,
		FileName:           name,
		SizeBytes:          size,
		MIMEType:           mimeType,
		CreatedAt:          now.UTC(),
	}

	if err := a.Validate(); err != nil {
		return Attachment{}, err
	}

	return a, nil
}

func (a Attachment) Validate() error {
	if a.ID == uuid.Nil || a.MessageID == uuid.Nil || a.FileID == uuid.Nil || a.BindingID == uuid.Nil || a.BindOperationID == uuid.Nil || a.ReleaseOperationID == uuid.Nil || a.BindOperationID == a.ReleaseOperationID || a.SizeBytes <= 0 || a.CreatedAt.IsZero() || strings.TrimSpace(a.FileName) == "" || strings.IndexFunc(a.FileName, unicode.IsControl) >= 0 {
		return fmt.Errorf("%w: confirmed attachment identity, metadata and binding are required", domain.ErrInvalid)
	}

	base, params, err := mime.ParseMediaType(a.MIMEType)
	if err != nil || len(params) != 0 || base != a.MIMEType {
		return fmt.Errorf("%w: canonical MIME is required", domain.ErrInvalid)
	}

	return nil
}

func (a Attachment) SameBinding(b Attachment) bool {
	return a.ID == b.ID && a.MessageID == b.MessageID && a.FileID == b.FileID && a.BindingID == b.BindingID && a.BindOperationID == b.BindOperationID && a.ReleaseOperationID == b.ReleaseOperationID && a.FileName == b.FileName && a.SizeBytes == b.SizeBytes && a.MIMEType == b.MIMEType
}
