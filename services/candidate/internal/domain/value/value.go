package value

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
)

func CheckChange(version int64, updated, now time.Time) error {
	if version < 1 || version == math.MaxInt64 || now.IsZero() || now.Before(updated) {
		return fmt.Errorf("%w: invalid revision or modification time", domain.ErrInvalid)
	}
	return nil
}

func IDs(ids ...uuid.UUID) error {
	for _, id := range ids {
		if id == uuid.Nil {
			return fmt.Errorf("%w: identifier must be nonzero", domain.ErrInvalid)
		}
	}

	return nil
}

func Text(s string, max int) bool { return strings.TrimSpace(s) != "" && len([]rune(s)) <= max }

func ValidateDate(d time.Time) error {
	if d.IsZero() || d.Year() < 1 || d.Year() > 9999 {
		return fmt.Errorf("%w: a valid date is required", domain.ErrInvalid)
	}
	return nil
}

func Dates(start, end time.Time) error {
	for _, date := range []time.Time{
		start,
		end,
	} {
		if !date.IsZero() {
			if err := ValidateDate(date); err != nil {
				return err
			}
		}
	}
	if !start.IsZero() && !end.IsZero() && end.Before(start) {
		return fmt.Errorf("%w: end date precedes start date", domain.ErrInvalid)
	}
	return nil
}
