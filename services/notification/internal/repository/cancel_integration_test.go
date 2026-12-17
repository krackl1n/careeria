package repository_test

import (
	"errors"
	"testing"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain"
	"github.com/krackl1n/careeria/services/notification/internal/domain/job"
)

func TestCancel(t *testing.T) {
	for _, tt := range []struct {
		name         string
		claim        bool
		wrongVersion bool
		want         error
	}{
		{name: "pending"},
		{name: "version", wrongVersion: true, want: domain.ErrConflict},
		{name: "processing", claim: true, want: domain.ErrConflict},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			j := schedule(t, f)
			if tt.claim {
				j = claim(t, f)
			}
			expected := j.Version
			if tt.wrongVersion {
				expected++
			}
			result, err := f.service.Cancel(t.Context(), f.actor, j.ID, expected)
			if !errors.Is(err, tt.want) {
				t.Fatalf("want %v, got %v", tt.want, err)
			}
			if err == nil && result.Status != job.Cancelled {
				t.Fatal("not cancelled")
			}
		})
	}
}
