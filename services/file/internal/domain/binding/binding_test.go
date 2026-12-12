package binding

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
)

func newBinding(t *testing.T) *Binding {
	t.Helper()
	b, err := New(uuid.New(), uuid.New(), uuid.New(), uuid.New(), "candidate", "resume_version", time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestRelease(t *testing.T) {
	for _, tt := range []struct {
		name         string
		caller       string
		active       bool
		repeat       bool
		differentKey bool
		want         error
	}{
		{name: "pending", caller: "candidate"},
		{name: "active", caller: "candidate", active: true},
		{name: "same operation", caller: "candidate", repeat: true},
		{
			name:         "new operation on released binding",
			caller:       "candidate",
			repeat:       true,
			differentKey: true,
			want:         domain.ErrOperationReused,
		},
		{name: "another service", caller: "hiring", want: domain.ErrForbidden},
	} {
		t.Run(tt.name, func(t *testing.T) {
			b := newBinding(t)
			if tt.active {
				if err := b.Activate(b.CreatedAt); err != nil {
					t.Fatal(err)
				}
			}
			operation := uuid.New()
			changed, err := b.Release(tt.caller, operation, b.CreatedAt)
			if tt.caller != "candidate" {
				if !errors.Is(err, tt.want) {
					t.Fatal(err)
				}
				return
			}
			if err != nil || !changed {
				t.Fatal(err)
			}
			before := b.Version
			if tt.repeat {
				if tt.differentKey {
					operation = uuid.New()
				}
				changed, err = b.Release(tt.caller, operation, b.CreatedAt)
				if !errors.Is(err, tt.want) || changed || b.Version != before {
					t.Fatalf("replay changed binding: %v", err)
				}
			}
			if b.Status != Released || b.ReleasedAt.IsZero() {
				t.Fatal("binding did not release")
			}
			if err := b.Activate(b.CreatedAt); !errors.Is(err, domain.ErrState) {
				t.Fatal("released binding reactivated")
			}
		})
	}
}

func TestRequireActive(t *testing.T) {
	for _, tt := range []struct {
		name            string
		caller          string
		activate        bool
		foreignResource bool
		want            error
	}{
		{"active", "candidate", true, false, nil},
		{"pending", "candidate", false, false, domain.ErrState},
		{"another service", "hiring", true, false, domain.ErrForbidden},
		{"another resource", "candidate", true, true, domain.ErrForbidden},
	} {
		t.Run(tt.name, func(t *testing.T) {
			b := newBinding(t)
			if tt.activate {
				if err := b.Activate(b.CreatedAt); err != nil {
					t.Fatal(err)
				}
			}
			id := b.ResourceID
			if tt.foreignResource {
				id = uuid.New()
			}
			if err := b.RequireActive(tt.caller, b.ResourceType, id); !errors.Is(err, tt.want) {
				t.Fatalf("want %v, got %v", tt.want, err)
			}
		})
	}
}

func TestMatchBind(t *testing.T) {
	for _, tt := range []struct {
		name               string
		differentOperation bool
		differentFile      bool
		want               error
	}{
		{name: "same binding"},
		{name: "different operation", differentOperation: true, want: domain.ErrOperationReused},
		{name: "different file", differentFile: true, want: domain.ErrOperationReused},
	} {
		t.Run(tt.name, func(t *testing.T) {
			b := newBinding(t)
			fileID, operation := b.FileID, b.BindOperationID
			if tt.differentOperation {
				operation = uuid.New()
			}
			if tt.differentFile {
				fileID = uuid.New()
			}
			if err := b.MatchBind(b.OwnerService, fileID, b.ResourceID, operation, b.ResourceType); !errors.Is(err, tt.want) {
				t.Fatal(err)
			}
		})
	}
}
