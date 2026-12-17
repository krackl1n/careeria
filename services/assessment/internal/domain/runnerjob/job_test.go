package runnerjob_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/assessmenttype"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/runnerjob"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
	"github.com/krackl1n/careeria/services/assessment/internal/testutil"
)

func pending(t *testing.T) *runnerjob.Job {
	t.Helper()
	source := testutil.Published(t, testutil.StrictPolicy(t), assessmenttype.PracticalCode, 1)
	current := testutil.Started(t, source, nil)
	attempt := testutil.Attempt(t, current, source, 0, testutil.Now.Add(2*time.Minute), submission.Pending)
	job, err := runnerjob.New(attempt, attempt.CreatedAt)
	if err != nil {
		t.Fatal(err)
	}
	return job
}

func TestClaim(t *testing.T) {
	for _, tc := range []struct {
		name                     string
		future, busy, emptyToken bool
		want                     error
	}{
		{name: "due"}, {name: "not due", future: true, want: domain.ErrNotReady}, {name: "already leased", busy: true, want: domain.ErrState}, {name: "empty token", emptyToken: true, want: domain.ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			job := pending(t)
			now := job.CreatedAt
			token := uuid.New()
			if tc.future {
				job.NextAttemptAt = now.Add(time.Hour)
			}
			if tc.busy {
				if err := job.Claim(uuid.New(), time.Minute, now); err != nil {
					t.Fatal(err)
				}
			}
			if tc.emptyToken {
				token = uuid.Nil
			}
			before := *job
			err := job.Claim(token, time.Minute, now)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v", err)
			}
			if err != nil {
				if !reflect.DeepEqual(before, *job) {
					t.Fatal("failed claim changed job")
				}
				return
			}
			if job.Status != runnerjob.Dispatching || job.Attempts != 1 || job.LeaseToken != token || job.RunnerOperationID != before.RunnerOperationID {
				t.Fatal("invalid claim")
			}
		})
	}
}

func TestMarkDispatched(t *testing.T) {
	for _, tc := range []struct {
		name             string
		foreign, expired bool
		want             error
	}{
		{name: "current lease"}, {name: "wrong token", foreign: true, want: domain.ErrLeaseLost}, {name: "lease equality", expired: true, want: domain.ErrLeaseLost},
	} {
		t.Run(tc.name, func(t *testing.T) {
			job := pending(t)
			now := job.CreatedAt
			token := uuid.New()
			if err := job.Claim(token, time.Minute, now); err != nil {
				t.Fatal(err)
			}
			if tc.foreign {
				token = uuid.New()
			}
			if tc.expired {
				now = job.LeaseUntil
			}
			before := *job
			err := job.MarkDispatched(token, now)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v", err)
			}
			if err != nil && !reflect.DeepEqual(before, *job) {
				t.Fatal("failed dispatch changed job")
			}
			if err == nil && (job.Status != runnerjob.Dispatched || job.LeaseToken != uuid.Nil || !job.LeaseUntil.IsZero()) {
				t.Fatal("dispatch did not release lease")
			}
		})
	}
}

func TestRetryAt(t *testing.T) {
	for _, tc := range []struct {
		name       string
		maximum    int
		code       string
		wantStatus runnerjob.Status
		want       error
	}{
		{name: "retry", maximum: 3, code: "UNAVAILABLE", wantStatus: runnerjob.Retry}, {name: "exhausted", maximum: 1, code: "UNAVAILABLE", wantStatus: runnerjob.Failed},
		{name: "raw error rejected", maximum: 3, code: "dial 127.0.0.1: secret", want: domain.ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			job := pending(t)
			now := job.CreatedAt
			token := uuid.New()
			if err := job.Claim(token, time.Minute, now); err != nil {
				t.Fatal(err)
			}
			before := *job
			err := job.RetryAt(token, now.Add(time.Minute), tc.maximum, tc.code, now)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v", err)
			}
			if err != nil {
				if !reflect.DeepEqual(before, *job) {
					t.Fatal("failure changed job")
				}
				return
			}
			if job.Status != tc.wantStatus || job.LeaseToken != uuid.Nil || job.RunnerOperationID != before.RunnerOperationID {
				t.Fatal("retry changed stable operation or kept lease")
			}
		})
	}
}

func TestRecoverExpired(t *testing.T) {
	for _, tc := range []struct {
		name       string
		expired    bool
		maximum    int
		wantStatus runnerjob.Status
		want       error
	}{
		{name: "early", maximum: 3, want: domain.ErrLeaseLost}, {name: "recover exact expiry", expired: true, maximum: 3, wantStatus: runnerjob.Retry}, {name: "exhausted", expired: true, maximum: 1, wantStatus: runnerjob.Failed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			job := pending(t)
			now := job.CreatedAt
			old := uuid.New()
			if err := job.Claim(old, time.Minute, now); err != nil {
				t.Fatal(err)
			}
			if tc.expired {
				now = job.LeaseUntil
			}
			err := job.RecoverExpired(now, tc.maximum, now)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v", err)
			}
			if err != nil {
				return
			}
			if job.Status != tc.wantStatus {
				t.Fatal("wrong recovery transition")
			}
			if job.Status == runnerjob.Retry {
				if err := job.Claim(uuid.New(), time.Minute, now); err != nil {
					t.Fatal(err)
				}
			}
			if err := job.MarkDispatched(old, now); !errors.Is(err, domain.ErrLeaseLost) {
				t.Fatalf("stale worker accepted: %v", err)
			}
		})
	}
}
