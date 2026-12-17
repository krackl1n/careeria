package file

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
	"github.com/krackl1n/careeria/services/file/internal/domain/check"
	"github.com/krackl1n/careeria/services/file/internal/domain/content"
	"github.com/krackl1n/careeria/services/file/internal/domain/policy"
)

var purposeKey = regexp.MustCompile(`^[a-z][a-z0-9_]{0,127}$`)

type File struct {
	ID               uuid.UUID
	OwnerIdentityID  uuid.UUID
	Purpose          string
	State            State
	DeclaredFilename string
	Declared         content.Declaration
	StorageObjectKey string
	StorageVersionID string
	Verified         *content.Metadata
	RejectionCode    string
	Version          int64
	CreatedAt        time.Time
	UpdatedAt        time.Time
	ReadyAt          time.Time
	DeletedAt        time.Time
}

func New(id, ownerIdentityID uuid.UUID, purpose, filename, objectKey string, declared content.Declaration, now time.Time) (*File, error) {
	if id == uuid.Nil || ownerIdentityID == uuid.Nil || !purposeKey.MatchString(purpose) || strings.TrimSpace(filename) == "" || strings.IndexFunc(filename, unicode.IsControl) >= 0 || strings.TrimSpace(objectKey) == "" || now.IsZero() {
		return nil, fmt.Errorf("%w: invalid file identity, purpose, filename, object key or creation time", domain.ErrInvalid)
	}
	if err := declared.Validate(); err != nil {
		return nil, err
	}
	if declared.SizeBytes != nil {
		size := *declared.SizeBytes
		declared.SizeBytes = &size
	}
	return &File{
		ID:               id,
		OwnerIdentityID:  ownerIdentityID,
		Purpose:          purpose,
		State:            Uploading,
		DeclaredFilename: filename,
		Declared:         declared,
		StorageObjectKey: objectKey,
		Version:          1,
		CreatedAt:        now.UTC(),
		UpdatedAt:        now.UTC(),
	}, nil
}

func (f *File) ExpectVersion(expected int64) error {
	if expected < 1 || f.Version != expected {
		return fmt.Errorf("%w: expected %d, actual %d", domain.ErrConflict, expected, f.Version)
	}
	return nil
}

func (f *File) checkChange(now time.Time) error {
	if now.IsZero() || now.Before(f.UpdatedAt) || f.Version < 1 || f.Version == math.MaxInt64 {
		return fmt.Errorf("%w: invalid file change time or version", domain.ErrInvalid)
	}
	return nil
}

func (f *File) BeginChecking(objectVersionID string, now time.Time) error {
	if f.State != Uploading {
		return fmt.Errorf("%w: only an uploading file can enter checking", domain.ErrState)
	}
	if strings.TrimSpace(objectVersionID) == "" {
		return fmt.Errorf("%w: immutable object version is required", domain.ErrInvalid)
	}
	if err := f.checkChange(now); err != nil {
		return err
	}
	f.StorageVersionID = objectVersionID
	f.State = Checking
	f.Version++
	f.UpdatedAt = now.UTC()
	return nil
}

func (f *File) MarkReady(actual content.Metadata, checks []*check.Check, purposePolicy policy.Content, now time.Time) error {
	if f.State != Checking {
		return fmt.Errorf("%w: file is not awaiting checks", domain.ErrState)
	}
	if f.StorageVersionID == "" {
		return fmt.Errorf("%w: no pinned object version", domain.ErrObjectVersion)
	}
	if err := f.checkChange(now); err != nil {
		return err
	}
	if err := purposePolicy.RequireContent(actual); err != nil {
		return err
	}
	if err := f.Declared.RequireMatches(actual); err != nil {
		return err
	}
	if err := purposePolicy.RequireChecks(f.ID, f.StorageVersionID, checks); err != nil {
		return err
	}
	for _, result := range checks {
		if result.CompletedAt.After(now) {
			return fmt.Errorf("%w: check completion is after readiness time", domain.ErrInvalid)
		}
	}
	f.Verified = &actual
	f.State = Ready
	f.ReadyAt = now.UTC()
	f.Version++
	f.UpdatedAt = now.UTC()
	return nil
}

func (f *File) Reject(resultCode string, now time.Time) error {
	if f.State != Checking {
		return fmt.Errorf("%w: only a checking file can be rejected", domain.ErrState)
	}
	if err := check.ValidateSafeCode(resultCode); err != nil {
		return err
	}
	if err := f.checkChange(now); err != nil {
		return err
	}
	f.State = Rejected
	f.RejectionCode = resultCode
	f.Version++
	f.UpdatedAt = now.UTC()
	return nil
}

func (f *File) RequireReady() error {
	if f.State != Ready || f.StorageObjectKey == "" || f.StorageVersionID == "" || f.Verified == nil || f.ReadyAt.IsZero() {
		return fmt.Errorf("%w: file has no downloadable verified version", domain.ErrState)
	}
	return f.Verified.Validate()
}

func (f *File) GuardBindingChange(expected int64, now time.Time) error {
	if err := f.ExpectVersion(expected); err != nil {
		return err
	}
	if !f.State.Valid() || f.State == Deleting || f.State == Deleted {
		return fmt.Errorf("%w: bindings cannot change while file is deleting", domain.ErrState)
	}
	if err := f.checkChange(now); err != nil {
		return err
	}
	f.Version++
	f.UpdatedAt = now.UTC()
	return nil
}

func (f *File) BeginDeleting(holdingBindings int, protectedOperation bool, now time.Time) error {
	if !f.State.Valid() || f.State == Deleting || f.State == Deleted {
		return fmt.Errorf("%w: deletion has already started", domain.ErrState)
	}
	if holdingBindings < 0 {
		return fmt.Errorf("%w: binding count is negative", domain.ErrInvalid)
	}
	if holdingBindings != 0 || protectedOperation {
		return fmt.Errorf("%w: active and pending bindings retain the file", domain.ErrRetained)
	}
	if err := f.checkChange(now); err != nil {
		return err
	}
	f.State = Deleting
	f.Version++
	f.UpdatedAt = now.UTC()
	return nil
}

func (f *File) MarkDeleted(now time.Time) error {
	if f.State != Deleting {
		return fmt.Errorf("%w: file is not deleting", domain.ErrState)
	}
	if err := f.checkChange(now); err != nil {
		return err
	}
	f.State = Deleted
	f.DeletedAt = now.UTC()
	f.Version++
	f.UpdatedAt = now.UTC()
	return nil
}

func (f *File) RequireUploading() error {
	if f.State != Uploading {
		return fmt.Errorf("%w: file no longer accepts upload writes", domain.ErrState)
	}
	return nil
}

func (f *File) RequireChecking() error {
	if f.State != Checking || f.StorageVersionID == "" {
		return fmt.Errorf("%w: file has no version awaiting checks", domain.ErrState)
	}
	return nil
}

func (f *File) RequireCleanup(holding int, horizon time.Time, grace time.Duration, now time.Time) error {
	if f.State != Deleting {
		return fmt.Errorf("%w: file is not deleting", domain.ErrState)
	}
	if holding != 0 || now.Before(horizon.Add(grace)) {
		return fmt.Errorf("%w: file is retained or write rights have not drained", domain.ErrRetained)
	}
	return nil
}

func (f *File) ConcludeChecks(actual content.Metadata, results []*check.Check, p policy.Content, now time.Time) (bool, error) {
	if err := f.RequireChecking(); err != nil {
		return false, err
	}
	for _, c := range results {
		if c == nil {
			return false, fmt.Errorf("%w: nil check result", domain.ErrInvalid)
		}
		if c.FileID != f.ID || c.ObjectVersionID != f.StorageVersionID {
			return false, domain.ErrObjectVersion
		}
		if c.Status == check.Failed {
			if err := f.Reject(c.ResultCode, now); err != nil {
				return false, err
			}
			return true, nil
		}
	}
	if err := p.RequireChecks(f.ID, f.StorageVersionID, results); err != nil {
		if errors.Is(err, domain.ErrChecksIncomplete) {
			return false, nil
		}
		return false, err
	}
	if err := f.MarkReady(actual, results, p, now); err != nil {
		if errors.Is(err, domain.ErrContentRejected) {
			if err := f.Reject("CONTENT_REJECTED", now); err != nil {
				return false, err
			}
			return true, nil
		}
		return false, err
	}
	return true, nil
}

func (f *File) RecordInspection(now time.Time) error {
	if err := f.RequireChecking(); err != nil {
		return err
	}
	if err := f.checkChange(now); err != nil {
		return err
	}
	f.Version++
	f.UpdatedAt = now.UTC()
	return nil
}
