package check

import (
	"fmt"
	"regexp"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
)

type Type string

const (
	MIME      Type = "MIME"
	Size      Type = "SIZE"
	Checksum  Type = "CHECKSUM"
	Antivirus Type = "ANTIVIRUS"
)

func (t Type) Valid() bool { return t == MIME || t == Size || t == Checksum || t == Antivirus }

func (t Type) ContentCheck() bool { return t == MIME || t == Size || t == Checksum }

type Status string

const (
	Pending Status = "PENDING"
	Running Status = "RUNNING"
	Passed  Status = "PASSED"
	Failed  Status = "FAILED"
	Error   Status = "ERROR"
)

var safeCode = regexp.MustCompile(`^[A-Z][A-Z0-9_]{0,63}$`)

func ValidateSafeCode(code string) error {
	if !safeCode.MatchString(code) {
		return fmt.Errorf("%w: a safe result code is required", domain.ErrInvalid)
	}
	return nil
}

type Check struct {
	ID              uuid.UUID
	FileID          uuid.UUID
	OperationID     uuid.UUID
	Type            Type
	ObjectVersionID string
	Status          Status
	ResultCode      string
	CreatedAt       time.Time
	StartedAt       time.Time
	CompletedAt     time.Time
}

func New(id, fileID, operationID uuid.UUID, kind Type, objectVersionID string, now time.Time) (*Check, error) {
	if id == uuid.Nil || fileID == uuid.Nil || operationID == uuid.Nil || !kind.Valid() || objectVersionID == "" || now.IsZero() {
		return nil, fmt.Errorf("%w: check identity, type, object version and time are required", domain.ErrInvalid)
	}
	return &Check{
		ID:              id,
		FileID:          fileID,
		OperationID:     operationID,
		Type:            kind,
		ObjectVersionID: objectVersionID,
		Status:          Pending,
		CreatedAt:       now.UTC(),
	}, nil
}

func (c *Check) Start(now time.Time) error {
	if c.Status != Pending {
		return fmt.Errorf("%w: only pending checks can start", domain.ErrState)
	}
	if now.IsZero() || now.Before(c.CreatedAt) {
		return fmt.Errorf("%w: invalid check start time", domain.ErrInvalid)
	}
	c.Status = Running
	c.StartedAt = now.UTC()
	return nil
}

func (c *Check) Finish(outcome Status, resultCode string, now time.Time) error {
	if c.Status != Running {
		return fmt.Errorf("%w: check is not running", domain.ErrState)
	}
	if outcome != Passed && outcome != Failed && outcome != Error {
		return fmt.Errorf("%w: invalid check result", domain.ErrInvalid)
	}
	if outcome != Passed {
		if err := ValidateSafeCode(resultCode); err != nil {
			return err
		}
	} else if resultCode != "" {
		if err := ValidateSafeCode(resultCode); err != nil {
			return err
		}
	}
	if now.IsZero() || now.Before(c.StartedAt) {
		return fmt.Errorf("%w: invalid check completion time", domain.ErrInvalid)
	}
	c.Status = outcome
	c.ResultCode = resultCode
	c.CompletedAt = now.UTC()
	return nil
}

func (c *Check) RequirePassed(fileID uuid.UUID, objectVersionID string) error {
	if c == nil || c.FileID != fileID || c.ObjectVersionID != objectVersionID {
		return fmt.Errorf("%w: file check does not match the pinned object", domain.ErrObjectVersion)
	}
	if c.Status == Failed {
		return fmt.Errorf("%w: %s check rejected the content", domain.ErrContentRejected, c.Type)
	}
	if c.ID == uuid.Nil || c.OperationID == uuid.Nil || !c.Type.Valid() || c.CreatedAt.IsZero() || c.StartedAt.Before(c.CreatedAt) || c.Status != Passed || c.StartedAt.IsZero() || c.CompletedAt.Before(c.StartedAt) {
		return fmt.Errorf("%w: %s check did not pass", domain.ErrChecksIncomplete, c.Type)
	}
	return nil
}
