package pgutil

import (
	"time"

	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

func Date(d *value.Date) *time.Time {
	if d == nil {
		return nil
	}
	t := time.Date(d.Year, d.Month, d.Day, 0, 0, 0, 0, time.UTC)
	return &t
}
func DomainDate(t *time.Time) *value.Date {
	if t == nil {
		return nil
	}
	return &value.Date{Year: t.Year(), Month: t.Month(), Day: t.Day()}
}
func Strings(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
