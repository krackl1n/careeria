package reservation

import (
	"fmt"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	"github.com/krackl1n/careeria/services/communication/internal/domain/attachment"
)

type Status string

const (
	Pending  Status = "PENDING"
	Bound    Status = "BOUND"
	Released Status = "RELEASED"
)

type Reservation struct {
	AttachmentID       uuid.UUID
	FileID             uuid.UUID
	BindOperationID    uuid.UUID
	ReleaseOperationID uuid.UUID
	Status             Status
	Confirmed          *attachment.Attachment
}

func New(attachmentID, fileID, bindID, releaseID uuid.UUID) (Reservation, error) {
	if attachmentID == uuid.Nil || fileID == uuid.Nil || bindID == uuid.Nil || releaseID == uuid.Nil || bindID == releaseID {
		return Reservation{}, fmt.Errorf("%w: stable attachment and binding operation identities are required", domain.ErrInvalid)
	}

	return Reservation{
		AttachmentID:       attachmentID,
		FileID:             fileID,
		BindOperationID:    bindID,
		ReleaseOperationID: releaseID,
		Status:             Pending,
	}, nil
}

func (r *Reservation) Confirm(a attachment.Attachment) (bool, error) {
	if err := a.Validate(); err != nil {
		return false, err
	}

	if a.ID != r.AttachmentID || a.FileID != r.FileID || a.BindOperationID != r.BindOperationID || a.ReleaseOperationID != r.ReleaseOperationID {
		return false, fmt.Errorf("%w: file binding receipt differs from reservation", domain.ErrOperationReused)
	}

	if r.Status == Released {
		return false, domain.ErrState
	}

	if r.Status == Bound {
		if r.Confirmed == nil || !r.Confirmed.SameBinding(a) {
			return false, domain.ErrOperationReused
		}

		return false, nil
	}

	if r.Status != Pending {
		return false, domain.ErrState
	}

	r.Confirmed = &a
	r.Status = Bound
	return true, nil
}

func (r *Reservation) Release(bindingID, operationID uuid.UUID) (bool, error) {
	if operationID != r.ReleaseOperationID || r.Confirmed == nil || r.Confirmed.BindingID != bindingID {
		return false, fmt.Errorf("%w: cleanup does not match confirmed binding", domain.ErrOperationReused)
	}

	if r.Status == Released {
		return false, nil
	}

	if r.Status != Bound {
		return false, domain.ErrAttachmentsPending
	}

	r.Status = Released
	return true, nil
}
