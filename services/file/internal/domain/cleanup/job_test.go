package cleanup

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
)

func newJob(t *testing.T) *Job {
	t.Helper()
	now := time.Now().UTC()
	j, err := New(uuid.New(), uuid.New(), uuid.New(), "UNBOUND", now.Add(time.Minute), now)
	if err != nil {
		t.Fatal(err)
	}
	return j
}

func TestClaim(t *testing.T) {
	for _, tt := range []struct {
		name  string
		early bool
		token uuid.UUID
		want  error
	}{
		{"due", false, uuid.New(), nil},
		{"write grants still valid", true, uuid.New(), domain.ErrState},
		{"missing token", false, uuid.Nil, domain.ErrInvalid},
	} {
		t.Run(tt.name, func(t *testing.T) {
			j := newJob(t)
			at := j.NotBefore
			if tt.early {
				at = j.CreatedAt
			}
			if err := j.Claim(tt.token, time.Minute, at); !errors.Is(err, tt.want) {
				t.Fatalf("want %v, got %v", tt.want, err)
			}
		})
	}
}

func TestSucceed(t *testing.T) {
	for _, tt := range []struct {
		name           string
		differentToken bool
		expired        bool
		want           error
	}{
		{name: "current lease"},
		{name: "stale worker", differentToken: true, want: domain.ErrLeaseLost},
		{name: "expired worker", expired: true, want: domain.ErrLeaseLost},
	} {
		t.Run(tt.name, func(t *testing.T) {
			j := newJob(t)
			token := uuid.New()
			if err := j.Claim(token, time.Minute, j.NotBefore); err != nil {
				t.Fatal(err)
			}
			at := j.NotBefore
			if tt.differentToken {
				token = uuid.New()
			}
			if tt.expired {
				at = j.LeaseUntil
			}
			before := j.Version
			err := j.Succeed(token, at)
			if !errors.Is(err, tt.want) {
				t.Fatalf("want %v, got %v", tt.want, err)
			}
			if err != nil && j.Version != before {
				t.Fatal("stale worker saved cleanup result")
			}
		})
	}
}

func TestRecoverExpired(t *testing.T) {
	for _, limit := range []int{1, 3} {
		t.Run(string(rune('0'+limit)), func(t *testing.T) {
			j := newJob(t)
			old := uuid.New()
			if err := j.Claim(old, time.Minute, j.NotBefore); err != nil {
				t.Fatal(err)
			}
			at := j.LeaseUntil
			if err := j.RecoverExpired(at, limit, at); err != nil {
				t.Fatal(err)
			}
			if limit == 1 {
				if j.State != Failed {
					t.Fatal("retry limit ignored")
				}
				return
			}
			if j.State != Retry {
				t.Fatal("expired job not retried")
			}
			next := uuid.New()
			if err := j.Claim(next, time.Minute, at); err != nil {
				t.Fatal(err)
			}
			if err := j.Succeed(old, at); !errors.Is(err, domain.ErrLeaseLost) {
				t.Fatal("old worker overwrote a new lease")
			}
		})
	}
}

func TestRetryAfter(t *testing.T) {
	for _, tt := range []struct {
		name            string
		limit           int
		invalidSchedule bool
		want            error
	}{
		{name: "retry", limit: 3},
		{name: "limit reached", limit: 1},
		{name: "invalid retry time", limit: 3, invalidSchedule: true, want: domain.ErrInvalid},
	} {
		t.Run(tt.name, func(t *testing.T) {
			j := newJob(t)
			token := uuid.New()
			at := j.NotBefore
			if err := j.Claim(token, time.Minute, at); err != nil {
				t.Fatal(err)
			}
			next := at.Add(time.Second)
			if tt.invalidSchedule {
				next = at.Add(-time.Second)
			}
			before := j.Version
			err := j.RetryAfter(token, "STORAGE_UNAVAILABLE", next, tt.limit, at)
			if !errors.Is(err, tt.want) {
				t.Fatalf("want %v, got %v", tt.want, err)
			}
			if err != nil {
				if j.Version != before {
					t.Fatal("invalid retry mutated job")
				}
				return
			}
			expected := Retry
			if tt.limit == 1 {
				expected = Failed
			}
			if j.State != expected || j.LeaseToken != uuid.Nil {
				t.Fatal("retry state or fencing was not saved")
			}
		})
	}
}
