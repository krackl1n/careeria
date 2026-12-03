package value

import (
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
)

// Revision is metadata of a single aggregate, never a shared profile-wide version.
type Revision struct {
	Version              int64
	CreatedAt, UpdatedAt time.Time
}

func (r Revision) Validate() error {
	if r.Version < 1 || r.CreatedAt.IsZero() || r.UpdatedAt.Before(r.CreatedAt) {
		return domain.ErrInvalid
	}
	return nil
}
func (r Revision) Check(expected int64, now time.Time) error {
	if expected != r.Version {
		return domain.ErrConflict
	}
	if r.Version == math.MaxInt64 || now.IsZero() || now.Before(r.UpdatedAt) {
		return domain.ErrInvalid
	}
	return nil
}
func (r *Revision) Advance(now time.Time) { r.Version++; r.UpdatedAt = now.UTC() }
func NewRevision(now time.Time) Revision {
	return Revision{Version: 1, CreatedAt: now.UTC(), UpdatedAt: now.UTC()}
}
func IDs(ids ...uuid.UUID) error {
	for _, id := range ids {
		if id == uuid.Nil {
			return domain.ErrInvalid
		}
	}
	return nil
}
func Text(s string, max int) bool { return strings.TrimSpace(s) != "" && len([]rune(s)) <= max }
func Clone[T any](p *T) *T {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

// Date represents a full calendar date, without timezone or partial-date semantics.
type Date struct {
	Year  int
	Month time.Month
	Day   int
}

func (d Date) Validate() error {
	t := time.Date(d.Year, d.Month, d.Day, 0, 0, 0, 0, time.UTC)
	if d.Year < 1 || d.Year > 9999 || t.Year() != d.Year || t.Month() != d.Month || t.Day() != d.Day {
		return domain.ErrInvalid
	}
	return nil
}
func (d Date) Before(other Date) bool {
	return time.Date(d.Year, d.Month, d.Day, 0, 0, 0, 0, time.UTC).Before(time.Date(other.Year, other.Month, other.Day, 0, 0, 0, 0, time.UTC))
}
func Dates(start, end *Date) error {
	for _, d := range []*Date{start, end} {
		if d != nil {
			if err := d.Validate(); err != nil {
				return err
			}
		}
	}
	if start != nil && end != nil && end.Before(*start) {
		return domain.ErrInvalid
	}
	return nil
}
