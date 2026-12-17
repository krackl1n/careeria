package uploadsession

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
)

func newSession(t *testing.T) *Session {
	t.Helper()
	now := time.Now().UTC()
	s, err := New(uuid.New(), uuid.New(), uuid.New(), uuid.New(), "candidate", "hash", now.Add(time.Hour), now)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestMatchBegin(t *testing.T) {
	for _, tt := range []struct {
		name   string
		caller string
		hash   string
		want   error
	}{
		{"same", "candidate", "hash", nil},
		{"different caller", "hiring", "hash", domain.ErrForbidden},
		{"changed request", "candidate", "other", domain.ErrOperationReused},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := newSession(t)
			if err := s.MatchBegin(tt.caller, s.BeginOperationID, tt.hash); !errors.Is(err, tt.want) {
				t.Fatalf("want %v, got %v", tt.want, err)
			}
		})
	}
}

func TestInitialize(t *testing.T) {
	for _, tt := range []struct {
		name      string
		cancelled bool
		expired   bool
		want      error
	}{
		{name: "initialized"},
		{name: "late storage reply", cancelled: true, want: domain.ErrState},
		{name: "session deadline", expired: true, want: domain.ErrExpired},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := newSession(t)
			at := s.CreatedAt
			if tt.cancelled {
				if err := s.Cancel(at); err != nil {
					t.Fatal(err)
				}
			}
			if tt.expired {
				at = s.ExpiresAt
			}
			before := s.Version
			err := s.Initialize("multipart", at)
			if !errors.Is(err, tt.want) {
				t.Fatalf("want %v, got %v", tt.want, err)
			}
			if err != nil && (s.MultipartUploadID != "" || s.Version != before) {
				t.Fatal("late storage reply resurrected the session")
			}
		})
	}
}

func TestRecordWriteGrant(t *testing.T) {
	for _, tt := range []struct {
		name     string
		duration time.Duration
		want     error
	}{{"valid", 10 * time.Minute, nil}, {"past", 0, domain.ErrInvalid}, {"beyond session", 2 * time.Hour, domain.ErrInvalid}} {
		t.Run(tt.name, func(t *testing.T) {
			s := newSession(t)
			if err := s.Initialize("multipart", s.CreatedAt); err != nil {
				t.Fatal(err)
			}
			at := s.CreatedAt
			err := s.RecordWriteGrant(at.Add(tt.duration), at)
			if !errors.Is(err, tt.want) {
				t.Fatalf("want %v, got %v", tt.want, err)
			}
			if err == nil {
				largest := s.LastUploadURLExpiresAt
				if err := s.RecordWriteGrant(at.Add(time.Minute), at); err != nil {
					t.Fatal(err)
				}
				if s.LastUploadURLExpiresAt != largest {
					t.Fatal("write grant horizon moved backwards")
				}
			}
		})
	}
}

func TestComplete(t *testing.T) {
	for _, tt := range []struct {
		name      string
		cancelled bool
		expired   bool
		want      error
	}{
		{name: "completed"},
		{name: "late complete after cancel", cancelled: true, want: domain.ErrState},
		{name: "late complete after expiry", expired: true, want: domain.ErrState},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := newSession(t)
			now := s.CreatedAt
			if err := s.Initialize("multipart", now); err != nil {
				t.Fatal(err)
			}
			if err := s.StartCompletion(now); err != nil {
				t.Fatal(err)
			}
			if tt.cancelled {
				if err := s.Cancel(now); err != nil {
					t.Fatal(err)
				}
			}
			if tt.expired {
				now = s.ExpiresAt
				if err := s.Expire(now); err != nil {
					t.Fatal(err)
				}
			}
			before := s.State
			err := s.Complete(now)
			if !errors.Is(err, tt.want) {
				t.Fatalf("want %v, got %v", tt.want, err)
			}
			if err != nil && s.State != before {
				t.Fatal("late completion changed terminal state")
			}
		})
	}
}

func TestCancel(t *testing.T) {
	for _, state := range []State{Initializing, Uploading, Completing, Completed, Cancelled, Expired} {
		t.Run(string(state), func(t *testing.T) {
			s := newSession(t)
			s.State = state
			err := s.Cancel(s.CreatedAt)
			if state.Terminal() {
				if !errors.Is(err, domain.ErrState) {
					t.Fatal(err)
				}
			} else if err != nil || s.State != Cancelled {
				t.Fatal("session was not cancelled")
			}
		})
	}
}

func TestCleanupNotBefore(t *testing.T) {
	for _, grace := range []time.Duration{0, time.Minute, -time.Second} {
		t.Run(grace.String(), func(t *testing.T) {
			s := newSession(t)
			deadline, err := s.CleanupNotBefore(grace)
			if grace < 0 {
				if !errors.Is(err, domain.ErrInvalid) {
					t.Fatal(err)
				}
				return
			}
			if err != nil || deadline.Before(s.ExpiresAt.Add(grace)) {
				t.Fatal("cleanup can run before write permission horizon")
			}
		})
	}
}
