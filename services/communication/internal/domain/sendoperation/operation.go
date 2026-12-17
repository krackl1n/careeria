package sendoperation

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	"github.com/krackl1n/careeria/services/communication/internal/domain/attachment"
	"github.com/krackl1n/careeria/services/communication/internal/domain/message"
	"github.com/krackl1n/careeria/services/communication/internal/domain/policy"
	"github.com/krackl1n/careeria/services/communication/internal/domain/reservation"
)

var safeCode = regexp.MustCompile(`^[A-Z][A-Z0-9_]{0,63}$`)

type Operation struct {
	ID               uuid.UUID
	ConversationID   uuid.UUID
	SenderID         uuid.UUID
	MessageID        uuid.UUID
	RequestHash      string
	Content          string
	ReplyToMessageID uuid.UUID
	Reservations     []reservation.Reservation
	Status           Status
	FailureCode      string
	MessageSequence  int64
	Version          int64
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

func New(
	id, conversationID, senderID, messageID uuid.UUID,
	hash, text string,
	replyID uuid.UUID,
	files []reservation.Reservation,
	p policy.Messaging,
	now time.Time,
) (*Operation, error) {
	if id == uuid.Nil || conversationID == uuid.Nil || senderID == uuid.Nil || messageID == uuid.Nil || replyID == messageID || strings.TrimSpace(hash) == "" || now.IsZero() {
		return nil, fmt.Errorf("%w: send operation identity, hash and time are required", domain.ErrInvalid)
	}

	if err := p.RequireBody(text, len(files)); err != nil {
		return nil, err
	}

	fileIDs := map[uuid.UUID]bool{}
	operations := map[uuid.UUID]bool{}
	attachments := map[uuid.UUID]bool{}
	for _, r := range files {
		if r.FileID == uuid.Nil || r.AttachmentID == uuid.Nil || r.BindOperationID == uuid.Nil || r.ReleaseOperationID == uuid.Nil || r.Status != reservation.Pending || r.Confirmed != nil || fileIDs[r.FileID] || operations[r.BindOperationID] || operations[r.ReleaseOperationID] || r.BindOperationID == r.ReleaseOperationID || attachments[r.AttachmentID] {
			return nil, fmt.Errorf("%w: reservations must be unique and pending", domain.ErrInvalid)
		}

		fileIDs[r.FileID] = true
		attachments[r.AttachmentID] = true
		operations[r.BindOperationID] = true
		operations[r.ReleaseOperationID] = true
	}

	return &Operation{
		ID:               id,
		ConversationID:   conversationID,
		SenderID:         senderID,
		MessageID:        messageID,
		RequestHash:      hash,
		Content:          text,
		ReplyToMessageID: replyID,
		Reservations:     append([]reservation.Reservation(nil), files...),
		Status:           Preparing,
		Version:          1,
		CreatedAt:        now.UTC(),
		UpdatedAt:        now.UTC(),
	}, nil
}

func (o *Operation) Match(senderID, conversationID uuid.UUID, hash string) error {
	if o.SenderID != senderID || o.ConversationID != conversationID || o.RequestHash != hash {
		return fmt.Errorf("%w: send attributes differ", domain.ErrOperationReused)
	}

	return nil
}

func (o *Operation) ExpectVersion(expected int64) error {
	if expected < 1 || o.Version != expected {
		return fmt.Errorf("%w: send operation version differs", domain.ErrConflict)
	}

	return nil
}

func (o *Operation) checkChange(now time.Time) error {
	if now.IsZero() || now.Before(o.UpdatedAt) || o.Version < 1 || o.Version == math.MaxInt64 {
		return fmt.Errorf("%w: invalid send change time or version", domain.ErrInvalid)
	}

	return nil
}

func (o *Operation) RecordBinding(a attachment.Attachment, now time.Time) (bool, error) {
	if o.Status != Preparing && o.Status != Ready && o.Status != Failed {
		return false, domain.ErrState
	}

	if a.MessageID != o.MessageID || a.CreatedAt.After(now) {
		return false, domain.ErrOperationReused
	}

	if err := o.checkChange(now); err != nil {
		return false, err
	}

	for i := range o.Reservations {
		if o.Reservations[i].FileID == a.FileID {
			if o.Status == Ready || o.Reservations[i].Status == reservation.Released {
				confirmed := o.Reservations[i].Confirmed
				if confirmed != nil && confirmed.SameBinding(a) {
					return false, nil
				}
				return false, domain.ErrOperationReused
			}
			changed, err := o.Reservations[i].Confirm(a)
			if err != nil {
				return false, err
			}

			if changed {
				o.Version++
				o.UpdatedAt = now.UTC()
			}

			return changed, nil
		}
	}

	return false, fmt.Errorf("%w: file is not reserved", domain.ErrInvalid)
}

func (o *Operation) MarkReady(p policy.Messaging, now time.Time) error {
	if o.Status != Preparing {
		return domain.ErrState
	}

	if err := o.checkChange(now); err != nil {
		return err
	}

	if err := p.RequireBody(o.Content, len(o.Reservations)); err != nil {
		return err
	}

	var total int64
	for _, r := range o.Reservations {
		if r.Status != reservation.Bound || r.Confirmed == nil {
			return domain.ErrAttachmentsPending
		}

		if err := r.Confirmed.Validate(); err != nil {
			return err
		}

		if err := p.RequireMIME(r.Confirmed.MIMEType); err != nil {
			return err
		}

		if r.Confirmed.SizeBytes > p.MaxAttachmentBytes-total {
			return fmt.Errorf("%w: prepared attachment bytes exceed policy", domain.ErrLimit)
		}

		total += r.Confirmed.SizeBytes
	}

	o.Status = Ready
	o.Version++
	o.UpdatedAt = now.UTC()
	return nil
}

func (o *Operation) Commit(m *message.Message, now time.Time) error {
	if o.Status != Ready {
		return domain.ErrState
	}

	if err := o.checkChange(now); err != nil {
		return err
	}

	if m == nil || m.ID != o.MessageID || m.ConversationID != o.ConversationID || m.SenderID != o.SenderID || m.Content != o.Content || m.ReplyToMessageID != o.ReplyToMessageID || m.Status != message.Sent || m.Version != 1 || m.CreatedAt.IsZero() || m.CreatedAt.Before(o.CreatedAt) || m.CreatedAt.After(now) || m.Sequence < 1 || len(m.Attachments) != len(o.Reservations) {
		return fmt.Errorf("%w: committed message differs from prepared send", domain.ErrOperationReused)
	}

	for _, r := range o.Reservations {
		matched := false
		for _, a := range m.Attachments {
			if r.Status == reservation.Bound && r.Confirmed != nil && r.Confirmed.SameBinding(a) {
				matched = true
				break
			}
		}

		if !matched {
			return domain.ErrOperationReused
		}
	}

	o.Status = Sent
	o.MessageSequence = m.Sequence
	o.Content = ""
	o.Version++
	o.UpdatedAt = now.UTC()
	return nil
}

func (o *Operation) Fail(code string, now time.Time) error {
	if o.Status != Preparing && o.Status != Ready {
		return domain.ErrState
	}

	if !safeCode.MatchString(code) {
		return fmt.Errorf("%w: safe send failure code is required", domain.ErrInvalid)
	}

	if err := o.checkChange(now); err != nil {
		return err
	}

	o.Status = Failed
	o.FailureCode = code
	o.Content = ""
	o.Version++
	o.UpdatedAt = now.UTC()
	return nil
}

func (o *Operation) RecordReleased(fileID, bindingID, releaseOperationID uuid.UUID, now time.Time) (bool, error) {
	if o.Status != Failed {
		return false, domain.ErrState
	}

	if err := o.checkChange(now); err != nil {
		return false, err
	}

	for i := range o.Reservations {
		if o.Reservations[i].FileID == fileID {
			changed, err := o.Reservations[i].Release(bindingID, releaseOperationID)
			if err != nil {
				return false, err
			}

			if changed {
				o.Version++
				o.UpdatedAt = now.UTC()
			}

			return changed, nil
		}
	}

	return false, domain.ErrNotFound
}

func (o *Operation) CleanupPending() bool {
	if o.Status != Failed {
		return false
	}

	for _, r := range o.Reservations {
		if r.Status != reservation.Released {
			return true
		}
	}

	return false
}

func (o *Operation) RequireOwner(actorID, conversationID uuid.UUID) error {
	if actorID == uuid.Nil || o.SenderID != actorID || o.ConversationID != conversationID {
		return fmt.Errorf("%w: send operation is not owned by actor", domain.ErrNotFound)
	}
	return nil
}
func (o *Operation) ConfirmedAttachments() ([]attachment.Attachment, error) {
	files := make([]attachment.Attachment, 0, len(o.Reservations))
	for _, r := range o.Reservations {
		if r.Status != reservation.Bound || r.Confirmed == nil {
			return nil, domain.ErrAttachmentsPending
		}
		files = append(files, *r.Confirmed)
	}
	return files, nil
}

func (o *Operation) ConfirmRelease(a attachment.Attachment, now time.Time) (bool, error) {
	if o.Status != Failed {
		return false, domain.ErrState
	}
	if a.MessageID != o.MessageID || a.CreatedAt.After(now) {
		return false, domain.ErrOperationReused
	}
	if err := o.checkChange(now); err != nil {
		return false, err
	}
	for i, current := range o.Reservations {
		if current.FileID != a.FileID {
			continue
		}
		if current.Status == reservation.Released {
			if current.Confirmed == nil || !current.Confirmed.SameBinding(a) {
				return false, domain.ErrOperationReused
			}
			return false, nil
		}
		if _, err := current.Confirm(a); err != nil {
			return false, err
		}
		if _, err := current.Release(a.BindingID, a.ReleaseOperationID); err != nil {
			return false, err
		}
		o.Reservations[i] = current
		o.Version++
		o.UpdatedAt = now.UTC()
		return true, nil
	}
	return false, domain.ErrNotFound
}

func (o *Operation) ReleaseUnbound(r reservation.Reservation, now time.Time) error {
	if o.Status != Failed {
		return fmt.Errorf("%w: only failed sends can cancel unbound reservations", domain.ErrState)
	}
	for i := range o.Reservations {
		current := &o.Reservations[i]
		if current.AttachmentID != r.AttachmentID {
			continue
		}
		if current.FileID != r.FileID || current.BindOperationID != r.BindOperationID || current.ReleaseOperationID != r.ReleaseOperationID {
			return domain.ErrOperationReused
		}
		if current.Status == reservation.Released {
			return nil
		}
		if current.Status != reservation.Pending || current.Confirmed != nil {
			return fmt.Errorf("%w: confirmed binding needs a release receipt", domain.ErrState)
		}
		if err := o.checkChange(now); err != nil {
			return err
		}
		o.Version++
		o.UpdatedAt = now.UTC()
		current.Status = reservation.Released
		return nil
	}
	return domain.ErrNotFound
}

func (o *Operation) ClaimRecovery(now time.Time) error {
	if o.Status != Preparing && o.Status != Ready && !o.CleanupPending() {
		return domain.ErrState
	}
	if err := o.checkChange(now); err != nil {
		return err
	}
	o.Version++
	o.UpdatedAt = now.UTC()
	return nil
}
