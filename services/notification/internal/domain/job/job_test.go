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
