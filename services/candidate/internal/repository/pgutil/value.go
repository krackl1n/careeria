package pgutil

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
)

func Date(d *value.Date) *time.Time {
	if d == nil {
		return nil
	}

	t := time.Date(d.Year, d.Month, d.Day, 0, 0, 0, 0, time.UTC)
	return &t
}

func DomainDate(d pgtype.Date) *value.Date {
	if !d.Valid {
		return nil
	}

	return &value.Date{
		Year:  d.Time.Year(),
		Month: d.Time.Month(),
		Day:   d.Time.Day(),
	}
}

func Strings(s []string) []string {
	if s == nil {
		return []string{}
	}

	return s
}

func UUID(v pgtype.UUID) *uuid.UUID {
	if !v.Valid {
		return nil
	}

	id := uuid.UUID(v.Bytes)
	return &id
}
