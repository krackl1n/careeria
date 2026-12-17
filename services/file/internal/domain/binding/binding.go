package binding

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
)

type Binding struct {
	ID                 uuid.UUID
	FileID             uuid.UUID
	OwnerService       string
	ResourceType       string
	ResourceID         uuid.UUID
	BindOperationID    uuid.UUID
	ReleaseOperationID uuid.UUID
	Status             Status
	Version            int64
	CreatedAt          time.Time
	UpdatedAt          time.Time
	ReleasedAt         time.Time
}

func New(id, fileID, resourceID, operationID uuid.UUID, ownerService, resourceType string, now time.Time) (*Binding, error) {
	if id == uuid.Nil || fileID == uuid.Nil || resourceID == uuid.Nil || operationID == uuid.Nil || strings.TrimSpace(ownerService) == "" || strings.TrimSpace(resourceType) == "" || now.IsZero() {
		return nil, fmt.Errorf("%w: binding identities, service and resource are required", domain.ErrInvalid)
	}
	return &Binding{
		ID:              id,
		FileID:          fileID,
		OwnerService:    ownerService,
		ResourceType:    resourceType,
		ResourceID:      resourceID,
		BindOperationID: operationID,
		Status:          Pending,
		Version:         1,
		CreatedAt:       now.UTC(),
		UpdatedAt:       now.UTC(),
	}, nil
}

func (b *Binding) ExpectVersion(expected int64) error {
	if expected < 1 || b.Version != expected {
		return fmt.Errorf("%w: expected binding version %d, actual %d", domain.ErrConflict, expected, b.Version)
	}
	return nil
}

func (b *Binding) MatchBind(callerService string, fileID, resourceID, operationID uuid.UUID, resourceType string) error {
	if callerService != b.OwnerService {
		return fmt.Errorf("%w: binding belongs to another service", domain.ErrForbidden)
	}
	if fileID != b.FileID || resourceID != b.ResourceID || resourceType != b.ResourceType || operationID != b.BindOperationID {
		return fmt.Errorf("%w: bind attributes differ", domain.ErrOperationReused)
	}
	return nil
}

func (b *Binding) checkChange(now time.Time) error {
	if now.IsZero() || now.Before(b.UpdatedAt) || b.Version < 1 || b.Version == math.MaxInt64 {
		return fmt.Errorf("%w: invalid binding change time or version", domain.ErrInvalid)
	}
	return nil
}

func (b *Binding) Activate(now time.Time) error {
	if b.Status != Pending {
		return fmt.Errorf("%w: only pending bindings can activate", domain.ErrState)
	}
	if err := b.checkChange(now); err != nil {
		return err
	}
	b.Status = Active
	b.UpdatedAt = now.UTC()
	b.Version++
	return nil
}

func (b *Binding) Release(callerService string, operationID uuid.UUID, now time.Time) (bool, error) {
	if callerService != b.OwnerService {
		return false, fmt.Errorf("%w: binding release belongs to another service", domain.ErrForbidden)
	}
	if operationID == uuid.Nil {
		return false, fmt.Errorf("%w: release operation is required", domain.ErrInvalid)
	}
	if b.Status == Released {
		if b.ReleaseOperationID != operationID {
			return false, fmt.Errorf("%w: release operation differs", domain.ErrOperationReused)
		}
		return false, nil
	}
	if b.Status != Pending && b.Status != Active {
		return false, fmt.Errorf("%w: binding cannot be released", domain.ErrState)
	}
	if err := b.checkChange(now); err != nil {
		return false, err
	}
	b.Status = Released
	b.ReleaseOperationID = operationID
	b.ReleasedAt = now.UTC()
	b.UpdatedAt = now.UTC()
	b.Version++
	return true, nil
}

func (b *Binding) RequireActive(callerService, resourceType string, resourceID uuid.UUID) error {
	if callerService != b.OwnerService || resourceType != b.ResourceType || resourceID != b.ResourceID {
		return fmt.Errorf("%w: binding scope differs", domain.ErrForbidden)
	}
	if b.Status != Active {
		return fmt.Errorf("%w: binding is not active", domain.ErrState)
	}
	return nil
}

func (b *Binding) RequireOwner(fileID uuid.UUID, caller string) error {
	if b.FileID != fileID || b.OwnerService != caller {
		return fmt.Errorf("%w: binding scope differs", domain.ErrForbidden)
	}
	return nil
}

func (b *Binding) RequirePending() error {
	if b.Status != Pending {
		return fmt.Errorf("%w: initial binding no longer awaits activation", domain.ErrState)
	}
	return nil
}
