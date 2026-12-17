package template

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
)

type Template struct {
	ID                  uuid.UUID
	CompanyID           uuid.UUID
	Title               string
	LastRevisionOrdinal uint32
	Version             int64
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

func New(id, companyID uuid.UUID, title string, now time.Time) (*Template, error) {
	if id == uuid.Nil || companyID == uuid.Nil || strings.TrimSpace(title) == "" || now.IsZero() {
		return nil, fmt.Errorf("%w: template identifiers, title and creation time are required", domain.ErrInvalid)
	}
	return &Template{
		ID:                  id,
		CompanyID:           companyID,
		Title:               strings.TrimSpace(title),
		LastRevisionOrdinal: 1,
		Version:             1,
		CreatedAt:           now.UTC(),
		UpdatedAt:           now.UTC(),
	}, nil
}

func (t *Template) Rename(title string, now time.Time) error {
	if err := t.checkChange(now); err != nil {
		return err
	}
	title = strings.TrimSpace(title)
	if title == "" {
		return fmt.Errorf("%w: template title is required", domain.ErrInvalid)
	}
	if title == t.Title {
		return nil
	}
	t.Title = title
	t.Version++
	t.UpdatedAt = now.UTC()
	return nil
}

func (t *Template) ReserveRevision(now time.Time) (uint32, error) {
	if err := t.checkChange(now); err != nil {
		return 0, err
	}
	if t.LastRevisionOrdinal == math.MaxUint32 {
		return 0, fmt.Errorf("%w: template revision ordinal overflow", domain.ErrInvalid)
	}
	t.LastRevisionOrdinal++
	t.Version++
	t.UpdatedAt = now.UTC()
	return t.LastRevisionOrdinal, nil
}

func (t *Template) ExpectVersion(expected int64) error {
	if t == nil || expected < 1 || t.Version != expected {
		return fmt.Errorf("%w: template version differs", domain.ErrVersionConflict)
	}
	return nil
}

func (t *Template) checkChange(now time.Time) error {
	if t == nil || t.ID == uuid.Nil || now.IsZero() || now.Before(t.UpdatedAt) || t.Version < 1 || t.Version == math.MaxInt64 {
		return fmt.Errorf("%w: invalid template change time or version", domain.ErrInvalid)
	}
	return nil
}

func (t *Template) RequireCompany(companyID uuid.UUID) error {
	if t == nil || companyID == uuid.Nil || t.CompanyID != companyID {
		return fmt.Errorf("template scope: %w", domain.ErrScope)
	}
	return nil
}
