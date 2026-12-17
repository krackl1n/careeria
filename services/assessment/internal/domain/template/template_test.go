package template

import (
	"errors"
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
)

var now = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

func TestNew(t *testing.T) {
	for _, tt := range []struct {
		name    string
		id      uuid.UUID
		company uuid.UUID
		title   string
		at      time.Time
		invalid bool
	}{
		{"valid", uuid.New(), uuid.New(), " Backend ", now, false},
		{"missing ID", uuid.Nil, uuid.New(), "Backend", now, true},
		{"missing company", uuid.New(), uuid.Nil, "Backend", now, true},
		{"empty title", uuid.New(), uuid.New(), " ", now, true},
		{"missing time", uuid.New(), uuid.New(), "Backend", time.Time{}, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			entity, err := New(tt.id, tt.company, tt.title, tt.at)
			if (err != nil) != tt.invalid {
				t.Fatal(err)
			}
			if err != nil {
				if !errors.Is(err, domain.ErrInvalid) {
					t.Fatal(err)
				}
				return
			}
			if entity.Title != "Backend" || entity.Version != 1 || entity.LastRevisionOrdinal != 1 || entity.CompanyID != tt.company {
				t.Fatal("template metadata lost")
			}
		})
	}
}

func TestRename(t *testing.T) {
	for _, tt := range []struct {
		name    string
		title   string
		at      time.Time
		want    error
		version int64
	}{
		{"rename", "Second", now.Add(time.Second), nil, 2},
		{"same title", "First", now.Add(time.Second), nil, 1},
		{"blank", " ", now.Add(time.Second), domain.ErrInvalid, 1},
		{"time moved backwards", "Second", now.Add(-time.Second), domain.ErrInvalid, 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			entity, _ := New(uuid.New(), uuid.New(), "First", now)
			before := *entity
			err := entity.Rename(tt.title, tt.at)
			if !errors.Is(err, tt.want) {
				t.Fatalf("got %v, want %v", err, tt.want)
			}
			if err != nil && !reflect.DeepEqual(before, *entity) {
				t.Fatal("failed rename mutated template")
			}
			if entity.Version != tt.version {
				t.Fatal("incorrect template version")
			}
		})
	}
}

func TestReserveRevision(t *testing.T) {
	for _, tt := range []struct {
		name    string
		ordinal uint32
		version int64
		want    error
	}{
		{"next revision", 1, 1, nil},
		{"ordinal overflow", math.MaxUint32, 1, domain.ErrInvalid},
		{"version overflow", 1, math.MaxInt64, domain.ErrInvalid},
	} {
		t.Run(tt.name, func(t *testing.T) {
			entity, _ := New(uuid.New(), uuid.New(), "First", now)
			entity.LastRevisionOrdinal = tt.ordinal
			entity.Version = tt.version
			before := *entity
			ordinal, err := entity.ReserveRevision(now.Add(time.Second))
			if !errors.Is(err, tt.want) {
				t.Fatal(err)
			}
			if err != nil {
				if !reflect.DeepEqual(before, *entity) {
					t.Fatal("failed reservation mutated template")
				}
				return
			}
			if ordinal != 2 || entity.Version != 2 {
				t.Fatal("revision guard was not advanced")
			}
		})
	}
}

func TestExpectVersion(t *testing.T) {
	for _, tt := range []struct {
		name     string
		expected int64
		want     error
	}{{"current", 1, nil}, {"zero", 0, domain.ErrVersionConflict}, {"stale", 2, domain.ErrVersionConflict}} {
		t.Run(tt.name, func(t *testing.T) {
			entity, _ := New(uuid.New(), uuid.New(), "First", now)
			if err := entity.ExpectVersion(tt.expected); !errors.Is(err, tt.want) {
				t.Fatal(err)
			}
		})
	}
}
