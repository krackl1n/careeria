package resumeversion

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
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
	Version          int64
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type Metadata struct {
	MIMEType  string
	SizeBytes int64
	Checksum  string
}

func New(id, resumeID, operationID uuid.UUID, ordinal int32, requestHash, filename string, now time.Time) (*Version, error) {
	if value.IDs(id, resumeID, operationID) != nil || now.IsZero() || ordinal < 1 || !value.Text(requestHash, 128) || !value.Text(filename, 255) {
		return nil, fmt.Errorf("%w: resumeversion requires valid identifiers and creation data", domain.ErrInvalid)
	}

	return &Version{
		ID:               id,
		ResumeID:         resumeID,
		OperationID:      operationID,
		Ordinal:          ordinal,
		RequestHash:      requestHash,
		OriginalFilename: filename,
		Status:           Uploading,
		Version:          1,
		CreatedAt:        now.UTC(),
		UpdatedAt:        now.UTC(),
	}, nil
}

func (a *Version) BindFile(fileID uuid.UUID, now time.Time) error {
	if err := a.checkChange(now); err != nil {
		return err
	}

	if a.Status != Uploading && a.Status != Checking {
		return domain.ErrState
	}

	if fileID == uuid.Nil {
		return fmt.Errorf("%w: file identifier must be nonzero", domain.ErrInvalid)
	}

	if a.FileID != nil {
		if *a.FileID == fileID {
			return nil
		}

		return domain.ErrState
	}

	a.FileID = &fileID
	a.advance(now)
	return nil
}

func (a *Version) Cancel(now time.Time) error {
	if err := a.checkChange(now); err != nil {
		return err
	}

	if a.Status == Cancelled {
		return nil
	}

	if a.Status != Uploading && a.Status != Checking {
		return domain.ErrState
	}

	a.Status = Cancelled
	a.advance(now)
	return nil
}

func (a *Version) Expire(now time.Time) error {
	if err := a.checkChange(now); err != nil {
		return err
	}

	if a.Status == Expired {
		return nil
	}

	if a.Status != Uploading && a.Status != Checking {
		return domain.ErrState
	}

	a.Status = Expired
	a.advance(now)
	return nil
}

func (a *Version) MarkReady(metadata Metadata, now time.Time) error {
	if err := a.checkChange(now); err != nil {
		return err
	}

	if a.Status != Checking || a.FileID == nil {
		return domain.ErrState
	}

	if err := metadata.Validate(); err != nil {
		return err
	}

	a.Verified = &metadata
	t := now.UTC()
	a.ReadyAt = &t
	a.Status = Ready
	a.advance(now)
	return nil
}

func (a *Version) Reject(now time.Time) error {
	if err := a.checkChange(now); err != nil {
		return err
	}

	if a.Status == Rejected {
		return nil
	}

	if a.Status != Checking {
		return domain.ErrState
	}

	a.Status = Rejected
	a.advance(now)
	return nil
}

func (a *Version) StartChecking(now time.Time) error {
	if err := a.checkChange(now); err != nil {
		return err
	}

	if a.Status == Checking {
		return nil
	}

	if a.Status != Uploading || a.FileID == nil {
		return domain.ErrState
	}

	a.Status = Checking
	a.advance(now)
	return nil
}

func (m Metadata) Validate() error {
	if !value.Text(m.MIMEType, 255) || m.SizeBytes <= 0 || !value.Text(m.Checksum, 256) {
		return fmt.Errorf("%w: verified file requires a MIME type, positive size and checksum", domain.ErrInvalid)
	}

	return nil
}

func (a *Version) checkChange(now time.Time) error {
	return value.CheckChange(a.Version, a.UpdatedAt, now)
}

func (a *Version) advance(now time.Time) {
	a.Version++
	a.UpdatedAt = now.UTC()
}

func (a *Version) ExpectVersion(expected int64) error {
	if expected < 1 || a.Version != expected {
		return fmt.Errorf("%w: resumeversion version changed", domain.ErrConflict)
	}
	return nil
}

func (a *Version) RequireResume(id uuid.UUID) error {
	if a.ResumeID != id {
		return fmt.Errorf("%w: version belongs to another resume", domain.ErrNotFound)
	}
	return nil
}

func (a *Version) MatchFingerprint(hash string) error {
	return domain.MatchFingerprint(a.RequestHash, hash)
}

func (a *Version) RequireUnfinished() error {
	if a.Status != Uploading && a.Status != Checking {
		return fmt.Errorf("%w: upload is already terminal", domain.ErrState)
	}
	return nil
}

type Observation struct {
	Resolved        bool
	Exists          bool
	BindingVerified bool
	OperationID     uuid.UUID
	IdentityID      uuid.UUID
	CandidateID     uuid.UUID
	ResumeVersionID uuid.UUID
	FileID          uuid.UUID
	Purpose         string
	Status          Status
	Metadata        *Metadata
}

func (a *Version) VerifyObservation(o Observation, identityID, candidateID uuid.UUID) error {
	if !o.Resolved || !o.Exists || o.OperationID != a.OperationID || o.IdentityID != identityID || o.CandidateID != candidateID || o.ResumeVersionID != a.ID || o.Purpose != "candidate_resume" || o.FileID == uuid.Nil {
		return fmt.Errorf("%w: file observation has a different upload binding", domain.ErrDependency)
	}
	if a.FileID != nil && *a.FileID != o.FileID {
		return fmt.Errorf("%w: upload file identity changed", domain.ErrDependency)
	}
	switch o.Status {
	case Uploading, Checking, Rejected, Expired:
	case Ready:
		if !o.BindingVerified || o.Metadata == nil || o.Metadata.Validate() != nil {
			return fmt.Errorf("%w: ready file has no verified metadata", domain.ErrDependency)
		}
	default:
		return fmt.Errorf("%w: unsupported file observation state", domain.ErrDependency)
	}
	return nil
}

func (a *Version) ObserveFile(o Observation, now time.Time) error {
	if err := a.RequireUnfinished(); err != nil {
		return err
	}
	next := *a
	if err := next.BindFile(o.FileID, now); err != nil {
		return err
	}
	if o.Status == Expired {
		if err := next.Expire(now); err != nil {
			return err
		}
	} else if o.Status != Uploading {
		if err := next.StartChecking(now); err != nil {
			return err
		}
		switch o.Status {
		case Checking:
		case Ready:
			if o.Metadata == nil {
				return domain.ErrDependency
			}
			if err := next.MarkReady(*o.Metadata, now); err != nil {
				return err
			}
		case Rejected:
			if err := next.Reject(now); err != nil {
				return err
			}
		default:
			return domain.ErrDependency
		}
	}
	*a = next
	return nil
}

func (a *Version) ConfirmReady(o Observation) error {
	if a.FileID == nil || *a.FileID != o.FileID || (o.Status == Ready && (a.Verified == nil || o.Metadata == nil || *a.Verified != *o.Metadata)) {
		return fmt.Errorf("%w: verified upload metadata changed", domain.ErrDependency)
	}
	return nil
}

func (a *Version) ExpireIfUnchanged(expected int64, now time.Time) (bool, error) {
	if a.Version != expected || (a.Status != Uploading && a.Status != Checking) {
		return false, nil
	}
	if err := a.Expire(now); err != nil {
		return false, err
	}
	return true, nil
}
