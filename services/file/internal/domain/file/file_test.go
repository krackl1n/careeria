package file

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
	"github.com/krackl1n/careeria/services/file/internal/domain/check"
	"github.com/krackl1n/careeria/services/file/internal/domain/content"
	"github.com/krackl1n/careeria/services/file/internal/domain/policy"
)

func newFile(t *testing.T) *File {
	t.Helper()
	now := time.Now().UTC()
	f, err := New(uuid.New(), uuid.New(), "candidate_resume", "resume.pdf", "private/"+uuid.NewString(), content.Declaration{}, now)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func passedChecks(t *testing.T, f *File) []*check.Check {
	t.Helper()
	results := []*check.Check{}
	for _, kind := range []check.Type{check.MIME, check.Size, check.Checksum, check.Antivirus} {
		c, err := check.New(uuid.New(), f.ID, uuid.New(), kind, f.StorageVersionID, f.UpdatedAt)
		if err != nil {
			t.Fatal(err)
		}
		if err := c.Start(f.UpdatedAt); err != nil {
			t.Fatal(err)
		}
		if err := c.Finish(check.Passed, "", f.UpdatedAt); err != nil {
			t.Fatal(err)
		}
		results = append(results, c)
	}
	return results
}

func TestNew(t *testing.T) {
	for _, tt := range []struct {
		name     string
		filename string
		purpose  string
		invalid  bool
	}{
		{"valid", "resume.pdf", "candidate_resume", false},
		{"unicode", "Резюме.pdf", "candidate_resume", false},
		{"blank", " ", "candidate_resume", true},
		{"header injection", "a\r\n.pdf", "candidate_resume", true},
		{"invalid purpose", "resume.pdf", "candidate resume", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f, err := New(uuid.New(), uuid.New(), tt.purpose, tt.filename, uuid.NewString(), content.Declaration{}, time.Now())
			if (err != nil) != tt.invalid {
				t.Fatalf("unexpected result %v", err)
			}
			if err == nil && (f.Version != 1 || f.State != Uploading || f.StorageVersionID != "") {
				t.Fatal("wrong initial file state")
			}
		})
	}
}

func TestBeginChecking(t *testing.T) {
	for _, tt := range []struct {
		name    string
		state   State
		version string
		want    error
	}{
		{"pinned", Uploading, "immutable-v1", nil},
		{"missing version", Uploading, "", domain.ErrInvalid},
		{"late after deleting", Deleting, "immutable-v1", domain.ErrState},
		{"cannot replace checked bytes", Checking, "immutable-v2", domain.ErrState},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newFile(t)
			f.State = tt.state
			if f.State == Checking {
				f.StorageVersionID = "immutable-v1"
			}
			before := f.Version
			err := f.BeginChecking(tt.version, f.UpdatedAt)
			if !errors.Is(err, tt.want) {
				t.Fatalf("want %v, got %v", tt.want, err)
			}
			if err != nil && f.Version != before {
				t.Fatal("failed change mutated version")
			}
			if tt.state == Checking && f.StorageVersionID != "immutable-v1" {
				t.Fatal("pinned bytes changed")
			}
		})
	}
}

func TestMarkReady(t *testing.T) {
	for _, tt := range []struct {
		name   string
		mutate func(*File, *content.Metadata, *[]*check.Check)
		want   error
	}{
		{name: "all checks passed"},
		{
			name:   "missing scanner result",
			mutate: func(_ *File, _ *content.Metadata, c *[]*check.Check) { *c = (*c)[:3] },
			want:   domain.ErrChecksIncomplete,
		},
		{
			name:   "scanner unavailable",
			mutate: func(_ *File, _ *content.Metadata, c *[]*check.Check) { (*c)[3].Status = check.Error },
			want:   domain.ErrChecksIncomplete,
		},
		{
			name:   "rejected content",
			mutate: func(_ *File, _ *content.Metadata, c *[]*check.Check) { (*c)[3].Status = check.Failed },
			want:   domain.ErrContentRejected,
		},
		{
			name:   "different object bytes",
			mutate: func(_ *File, _ *content.Metadata, c *[]*check.Check) { (*c)[0].ObjectVersionID = "another-version" },
			want:   domain.ErrObjectVersion,
		},
		{
			name:   "another file",
			mutate: func(_ *File, _ *content.Metadata, c *[]*check.Check) { (*c)[0].FileID = uuid.New() },
			want:   domain.ErrObjectVersion,
		},
		{
			name:   "duplicate check",
			mutate: func(_ *File, _ *content.Metadata, c *[]*check.Check) { *c = append(*c, (*c)[0]) },
			want:   domain.ErrInvalid,
		},
		{
			name:   "disallowed actual MIME",
			mutate: func(_ *File, m *content.Metadata, _ *[]*check.Check) { m.MIMEType = "application/x-executable" },
			want:   domain.ErrContentRejected,
		},
		{
			name:   "actual size exceeds purpose",
			mutate: func(_ *File, m *content.Metadata, _ *[]*check.Check) { m.SizeBytes = 1025 },
			want:   domain.ErrContentRejected,
		},
		{
			name:   "declared checksum differs",
			mutate: func(f *File, _ *content.Metadata, _ *[]*check.Check) { f.Declared.SHA256 = strings.Repeat("a", 64) },
			want:   domain.ErrContentRejected,
		},
		{
			name:   "declared size differs",
			mutate: func(f *File, _ *content.Metadata, _ *[]*check.Check) { n := int64(1); f.Declared.SizeBytes = &n },
			want:   domain.ErrContentRejected,
		},
		{name: "untrusted MIME is advisory", mutate: func(f *File, _ *content.Metadata, _ *[]*check.Check) {
			f.Declared.MIMEType = "application/octet-stream"
		}},
		{
			name:   "late scan after deletion began",
			mutate: func(f *File, _ *content.Metadata, _ *[]*check.Check) { f.State = Deleting },
			want:   domain.ErrState,
		},
		{
			name:   "late scan after rejected",
			mutate: func(f *File, _ *content.Metadata, _ *[]*check.Check) { f.State = Rejected },
			want:   domain.ErrState,
		},
		{name: "future scan completion", mutate: func(_ *File, _ *content.Metadata, c *[]*check.Check) {
			(*c)[3].CompletedAt = (*c)[3].CompletedAt.Add(time.Minute)
		}, want: domain.ErrInvalid},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newFile(t)
			if err := f.BeginChecking("immutable-v1", f.UpdatedAt); err != nil {
				t.Fatal(err)
			}
			checks := passedChecks(t, f)
			actual := content.Metadata{MIMEType: "application/pdf", SizeBytes: 1024, SHA256: strings.Repeat("b", 64)}
			if tt.mutate != nil {
				tt.mutate(f, &actual, &checks)
			}
			beforeState, beforeVersion := f.State, f.Version
			err := f.MarkReady(
				actual,
				checks,
				policy.Content{MaxSizeBytes: 1024, AllowedMIMETypes: []string{"application/pdf"}, SecurityChecks: []check.Type{check.Antivirus}},
				f.UpdatedAt,
			)
			if !errors.Is(err, tt.want) {
				t.Fatalf("want %v, got %v", tt.want, err)
			}
			if err == nil {
				if f.State != Ready || f.Verified == nil || f.StorageVersionID != "immutable-v1" || f.ReadyAt.IsZero() {
					t.Fatal("readiness incomplete")
				}
			} else if f.State != beforeState || f.Version != beforeVersion || f.Verified != nil {
				t.Fatal("failed verification mutated file")
			}
		})
	}
}

func TestBeginDeleting(t *testing.T) {
	for _, tt := range []struct {
		name      string
		bindings  int
		protected bool
		want      error
	}{
		{"unbound", 0, false, nil},
		{"active or pending binding", 1, false, domain.ErrRetained},
		{"operation in flight", 0, true, domain.ErrRetained},
		{"invalid count", -1, false, domain.ErrInvalid},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newFile(t)
			err := f.BeginDeleting(tt.bindings, tt.protected, f.UpdatedAt)
			if !errors.Is(err, tt.want) {
				t.Fatalf("want %v, got %v", tt.want, err)
			}
			if err == nil {
				if f.State != Deleting {
					t.Fatal("not deleting")
				}
				if err := f.GuardBindingChange(f.Version, f.UpdatedAt); !errors.Is(err, domain.ErrState) {
					t.Fatalf("deleting file accepted binding guard: %v", err)
				}
			}
		})
	}
}

func TestMarkDeleted(t *testing.T) {
	for _, state := range []State{Uploading, Checking, Ready, Rejected, Deleting, Deleted} {
		t.Run(string(state), func(t *testing.T) {
			f := newFile(t)
			f.State = state
			err := f.MarkDeleted(f.UpdatedAt)
			if state == Deleting {
				if err != nil || f.State != Deleted || f.DeletedAt.IsZero() {
					t.Fatal("deletion incomplete")
				}
			} else if !errors.Is(err, domain.ErrState) {
				t.Fatalf("unexpected deletion from %s: %v", state, err)
			}
		})
	}
}

func TestRequireReady(t *testing.T) {
	for _, tt := range []struct {
		name     string
		state    State
		metadata bool
		want     error
	}{
		{"ready", Ready, true, nil},
		{"missing metadata", Ready, false, domain.ErrState},
		{"deleting", Deleting, true, domain.ErrState},
		{"checking", Checking, false, domain.ErrState},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newFile(t)
			f.State = tt.state
			f.StorageVersionID = "v1"
			f.ReadyAt = f.CreatedAt
			if tt.metadata {
				f.Verified = &content.Metadata{MIMEType: "application/pdf", SizeBytes: 1, SHA256: strings.Repeat("a", 64)}
			}
			if err := f.RequireReady(); !errors.Is(err, tt.want) {
				t.Fatalf("want %v, got %v", tt.want, err)
			}
		})
	}
}

func TestGuardBindingChange(t *testing.T) {
	for _, tt := range []struct {
		name  string
		stale bool
		state State
		want  error
	}{
		{name: "upload binding guard", state: Uploading},
		{name: "ready binding guard", state: Ready},
		{name: "stale version", state: Ready, stale: true, want: domain.ErrConflict},
		{name: "cleanup already started", state: Deleting, want: domain.ErrState},
		{name: "invalid state", state: State("invalid"), want: domain.ErrState},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newFile(t)
			f.State = tt.state
			expected := f.Version
			if tt.stale {
				expected++
			}
			before := f.Version
			err := f.GuardBindingChange(expected, f.UpdatedAt)
			if !errors.Is(err, tt.want) {
				t.Fatalf("want %v, got %v", tt.want, err)
			}
			if err == nil && f.Version != before+1 {
				t.Fatal("binding guard did not advance")
			}
			if err != nil && f.Version != before {
				t.Fatal("failed guard advanced version")
			}
		})
	}
}
