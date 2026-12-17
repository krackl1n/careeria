package attachmentcleanup

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
)

func cleanupJob(t *testing.T) (*Job, time.Time) {
	t.Helper()
	now := time.Now()
	j, err := New(uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), "MESSAGE_DELETED", now, now)
	if err != nil {
		t.Fatal(err)
	}

	return j, now
}

func TestClaim(t *testing.T) {
	for _, tt := range []struct {
		name  string
		early bool
		want  error
	}{
		{"due", false, nil},
		{"not due", true, domain.ErrState},
	} {
		t.Run(tt.name, func(t *testing.T) {
			j, now := cleanupJob(t)
			if tt.early {
				j.NotBefore = now.Add(time.Hour)
			}

			err := j.Claim(uuid.New(), time.Minute, now)
			if !errors.Is(err, tt.want) {
				t.Fatal(err)
			}

			if err == nil && (j.State != Processing || j.Attempts != 1 || j.LeaseToken == uuid.Nil) {
				t.Fatal("claim was not recorded")
			}
		})
	}
}

func TestSucceed(t *testing.T) {
	for _, tt := range []struct {
		name    string
		wrong   bool
		expired bool
		want    error
	}{
		{name: "current lease"},
		{name: "foreign lease", wrong: true, want: domain.ErrLeaseLost},
		{name: "expired lease", expired: true, want: domain.ErrLeaseLost},
	} {
		t.Run(tt.name, func(t *testing.T) {
			j, now := cleanupJob(t)
			token := uuid.New()
			if err := j.Claim(token, time.Minute, now); err != nil {
				t.Fatal(err)
			}

			if tt.wrong {
				token = uuid.New()
			}

			if tt.expired {
				now = now.Add(time.Minute)
			}

			err := j.Succeed(token, now)
			if !errors.Is(err, tt.want) {
				t.Fatal(err)
			}

			if err == nil && (j.State != Succeeded || j.LeaseToken != uuid.Nil) {
				t.Fatal("cleanup did not complete")
			}
		})
	}
}

func TestRetryAfter(t *testing.T) {
	for _, tt := range []struct {
		name string
		max  int
		want State
	}{
		{"retry", 3, Retry},
		{"exhausted", 1, Failed},
	} {
		t.Run(tt.name, func(t *testing.T) {
			j, now := cleanupJob(t)
			token := uuid.New()
			if err := j.Claim(token, time.Minute, now); err != nil {
				t.Fatal(err)
			}

			operation := j.ReleaseOperationID
			if err := j.RetryAfter(token, "UNAVAILABLE", now.Add(time.Minute), tt.max, now); err != nil {
				t.Fatal(err)
			}

			if j.State != tt.want || j.LeaseToken != uuid.Nil || j.ReleaseOperationID != operation {
				t.Fatal("retry changed stable operation identity")
			}
		})
	}
}

func TestRecoverExpired(t *testing.T) {
	for _, tt := range []struct {
		name string
		age  time.Duration
		max  int
		want State
		err  error
	}{
		{"live lease", time.Second, 3, Processing, domain.ErrLeaseLost},
		{"expired lease", time.Minute, 3, Retry, nil},
		{"exhausted", time.Minute, 1, Failed, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			j, now := cleanupJob(t)
			token := uuid.New()
			if err := j.Claim(token, time.Minute, now); err != nil {
				t.Fatal(err)
			}

			now = now.Add(tt.age)
			err := j.RecoverExpired(now, tt.max, now)
			if !errors.Is(err, tt.err) || j.State != tt.want {
				t.Fatalf("recover %s: %v", j.State, err)
			}

			if err == nil {
				if err := j.Succeed(token, now); !errors.Is(err, domain.ErrLeaseLost) {
					t.Fatal("old worker still owns lease")
				}
			}
		})
	}
}
