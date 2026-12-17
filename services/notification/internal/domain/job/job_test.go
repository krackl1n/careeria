package job

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain"
	"github.com/krackl1n/careeria/services/notification/internal/domain/content"
)

func TestClaim(t *testing.T) {
	for _, tt := range []struct {
		name   string
		delay  time.Duration
		status Status
		token  uuid.UUID
		lease  time.Duration
		want   error
	}{
		{"due", 0, Pending, uuid.New(), time.Minute, nil},
		{"future", time.Hour, Pending, uuid.New(), time.Minute, domain.ErrState},
		{"finished", 0, Succeeded, uuid.New(), time.Minute, domain.ErrState},
		{"token", 0, Pending, uuid.Nil, time.Minute, domain.ErrInvalid},
		{"duration", 0, Pending, uuid.New(), 0, domain.ErrInvalid},
	} {
		t.Run(tt.name, func(t *testing.T) {
			now := time.Now()
			j, err := New(uuid.New(), uuid.New(), uuid.New(), uuid.New(), content.Parameters{}, now.Add(tt.delay), now)
			if err != nil {
				t.Fatal(err)
			}
			j.Status = tt.status
			err = j.Claim(tt.token, now, tt.lease)
			if !errors.Is(err, tt.want) {
				t.Fatalf("want %v, got %v", tt.want, err)
			}
			if err == nil && (j.Status != Processing || j.Version != 2) {
				t.Fatal("claim did not advance state")
			}
		})
	}
}

func TestRequireLease(t *testing.T) {
	for _, tt := range []struct {
		name      string
		different bool
		expired   bool
		want      error
	}{
		{name: "valid"},
		{name: "stale token", different: true, want: domain.ErrLeaseLost},
		{name: "expiry boundary", expired: true, want: domain.ErrLeaseLost},
	} {
		t.Run(tt.name, func(t *testing.T) {
			now := time.Now()
			token := uuid.New()
			j, err := New(uuid.New(), uuid.New(), uuid.New(), uuid.New(), nil, now, now)
			if err != nil {
				t.Fatal(err)
			}
			if err := j.Claim(token, now, time.Second); err != nil {
				t.Fatal(err)
			}
			at := now
			if tt.different {
				token = uuid.New()
			}
			if tt.expired {
				at = now.Add(time.Second)
			}
			if err := j.RequireLease(token, at); !errors.Is(err, tt.want) {
				t.Fatalf("want %v, got %v", tt.want, err)
			}
		})
	}
}

func TestRetryDelivery(t *testing.T) {
	for _, tc := range []struct {
		name    string
		limit   int
		stale   bool
		want    Status
		wantErr error
	}{
		{name: "retry", limit: 3, want: Retry},
		{name: "attempt limit", limit: 1, want: Failed},
		{name: "lease mismatch", limit: 3, stale: true, want: Processing, wantErr: domain.ErrLeaseLost},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now().UTC()
			token := uuid.New()
			j, err := New(uuid.New(), uuid.Nil, uuid.New(), uuid.New(), nil, now, now)
			if err != nil {
				t.Fatal(err)
			}
			if err := j.Claim(token, now, time.Minute); err != nil {
				t.Fatal(err)
			}
			if err := j.BeginAttempt(token, &content.Message{Body: "frozen"}, now); err != nil {
				t.Fatal(err)
			}
			if tc.stale {
				token = uuid.New()
			}
			next := now.Add(time.Second)
			err = j.RetryDelivery(token, now, next, tc.limit)
			if !errors.Is(err, tc.wantErr) || j.Status != tc.want {
				t.Fatalf("status %v, error %v", j.Status, err)
			}
			if (tc.want == Retry) != j.NextAttemptAt.Equal(next) || j.Rendered.Body != "frozen" {
				t.Fatal("invalid retry state")
			}
			if !tc.stale && (j.LeaseToken != uuid.Nil || !j.LeaseUntil.IsZero()) {
				t.Fatal("lease was not released")
			}
		})
	}
}
