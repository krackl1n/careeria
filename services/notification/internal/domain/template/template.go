package template

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain"
)

type Status string

const (
	Active   Status = "ACTIVE"
	Archived Status = "ARCHIVED"
)

type Template struct {
	ID        uuid.UUID
	Key       string
	Status    Status
	Version   int64
	CreatedAt time.Time
	UpdatedAt time.Time
}

func New(id uuid.UUID, key string, now time.Time) (*Template, error) {
	if id == uuid.Nil || strings.TrimSpace(key) == "" || now.IsZero() {
		return nil, fmt.Errorf("%w: template identity, key and time are required", domain.ErrInvalid)
	}
	return &Template{ID: id, Key: key, Status: Active, Version: 1, CreatedAt: now.UTC(), UpdatedAt: now.UTC()}, nil
}

func (t *Template) RequireActive() error {
	if t == nil || t.Status != Active {
		return fmt.Errorf("%w: template is inactive", domain.ErrState)
	}
	return nil
}

func (t *Template) Archive(now time.Time) error {
	if err := t.RequireActive(); err != nil {
		return err
	}
	if now.IsZero() || now.Before(t.UpdatedAt) || t.Version == math.MaxInt64 {
		return fmt.Errorf("%w: invalid template change", domain.ErrInvalid)
	}
	t.Status = Archived
	t.Version++
	t.UpdatedAt = now.UTC()
	return nil
}
