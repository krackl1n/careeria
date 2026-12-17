package directpair

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
)

func TestNew(t *testing.T) {
	low := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	high := uuid.MustParse("ffffffff-ffff-ffff-ffff-ffffffffffff")
	for _, tt := range []struct {
		name   string
		first  uuid.UUID
		second uuid.UUID
		want   error
	}{
		{"ordered", low, high, nil},
		{"reversed", high, low, nil},
		{"same", low, low, domain.ErrInvalid},
		{"nil first", uuid.Nil, high, domain.ErrInvalid},
		{"nil second", low, uuid.Nil, domain.ErrInvalid},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p, err := New(tt.first, tt.second)
			if !errors.Is(err, tt.want) {
				t.Fatalf("New: %v", err)
			}

			if err == nil && (p.Low != low || p.High != high) {
				t.Fatal("pair is not canonical")
			}
		})
	}
}
