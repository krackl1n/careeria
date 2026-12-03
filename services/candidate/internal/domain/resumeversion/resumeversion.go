package resumeversion

import (
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

const (
	Uploading Status = "UPLOADING"
	Checking  Status = "CHECKING"
	Ready     Status = "READY"
	Rejected  Status = "REJECTED"
	Expired   Status = "EXPIRED"
	Cancelled Status = "CANCELLED"
)

type Version struct {
	ID               uuid.UUID
	ResumeID         uuid.UUID
	OperationID      uuid.UUID
	Ordinal          int32
	RequestHash      string
	OriginalFilename string
	FileID           *uuid.UUID
	Status           Status
	Verified         *Metadata
	ReadyAt          *time.Time
	value.Revision
}

type Status string

type Metadata struct {
	MIMEType  string
	SizeBytes int64
	Checksum  string
}

func New(id, resumeID, operationID uuid.UUID, ordinal int32, requestHash, filename string, now time.Time) (*Version, error) {
	if value.IDs(id, resumeID, operationID) != nil || now.IsZero() || ordinal < 1 || !value.Text(requestHash, 128) || !value.Text(filename, 255) {
		return nil, domain.ErrInvalid
	}

	return &Version{
		ID:               id,
		ResumeID:         resumeID,
		OperationID:      operationID,
		Ordinal:          ordinal,
		RequestHash:      requestHash,
		OriginalFilename: filename,
		Status:           Uploading,
		Revision:         value.NewRevision(now),
	}, nil
}

func (a *Version) BindFile(fileID uuid.UUID, now time.Time) error {
	if err := a.CheckChange(now); err != nil {
		return err
	}

	if a.Status != Uploading && a.Status != Checking {
		return domain.ErrState
	}

	if fileID == uuid.Nil {
		return domain.ErrInvalid
	}

	if a.FileID != nil {
		if *a.FileID == fileID {
			return nil
		}

		return domain.ErrState
	}

	a.FileID = value.Clone(&fileID)
	a.Advance(now)
	return nil
}

func (a *Version) Cancel(now time.Time) error {
	if err := a.CheckChange(now); err != nil {
		return err
	}

	if a.Status == Cancelled {
		return nil
	}

	if a.Status != Uploading && a.Status != Checking {
		return domain.ErrState
	}

	a.Status = Cancelled
	a.Advance(now)
	return nil
}

func (a *Version) Expire(now time.Time) error {
	if err := a.CheckChange(now); err != nil {
		return err
	}

	if a.Status == Expired {
		return nil
	}

	if a.Status != Uploading && a.Status != Checking {
		return domain.ErrState
	}

	a.Status = Expired
	a.Advance(now)
	return nil
}

func (a *Version) MarkReady(metadata Metadata, now time.Time) error {
	if err := a.CheckChange(now); err != nil {
		return err
	}

	if a.Status != Checking || a.FileID == nil {
		return domain.ErrState
	}

	if err := metadata.Validate(); err != nil {
		return err
	}

	a.Verified = value.Clone(&metadata)
	t := now.UTC()
	a.ReadyAt = &t
	a.Status = Ready
	a.Advance(now)
	return nil
}

func (a *Version) Reject(now time.Time) error {
	if err := a.CheckChange(now); err != nil {
		return err
	}

	if a.Status == Rejected {
		return nil
	}

	if a.Status != Checking {
		return domain.ErrState
	}

	a.Status = Rejected
	a.Advance(now)
	return nil
}

func (a *Version) StartChecking(now time.Time) error {
	if err := a.CheckChange(now); err != nil {
		return err
	}

	if a.Status == Checking {
		return nil
	}

	if a.Status != Uploading || a.FileID == nil {
		return domain.ErrState
	}

	a.Status = Checking
	a.Advance(now)
	return nil
}

func (m Metadata) Validate() error {
	if !value.Text(m.MIMEType, 255) || m.SizeBytes <= 0 || !value.Text(m.Checksum, 256) {
		return domain.ErrInvalid
	}

	return nil
}
