package resumecleanup

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
)

var testTime = time.Date(2026, time.December, 8, 12, 0, 0, 0, time.UTC)

func job(t *testing.T) *Job {
	t.Helper()
	j, err := New(uuid.New(), uuid.New(), uuid.New(), uuid.New(), nil, "DELETED", testTime)
	if err != nil {
		t.Fatal(err)
	}
	return j
}

func TestJobClaim(t *testing.T) {
	for _, tt := range []struct {
		name    string
		prepare func(*Job)
		at      time.Time
		want    error
	}{
		{
			name: "pending",
			at:   testTime,
		},
		{
			name:    "retry in future",
			at:      testTime,
			prepare: func(j *Job) { at := testTime.Add(time.Minute); j.NextAttemptAt = &at },
			want:    domain.ErrConflict,
		},
		{
			name: "active lease",
			at:   testTime,
			prepare: func(j *Job) {
				if err := j.Claim(uuid.New(), testTime, time.Minute); err != nil {
					t.Fatal(err)
				}
			},
			want: domain.ErrConflict,
		},
		{
			name: "expired lease",
			at:   testTime.Add(time.Minute),
			prepare: func(j *Job) {
				if err := j.Claim(uuid.New(), testTime, time.Second); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name:    "done",
			at:      testTime,
			prepare: func(j *Job) { j.Status = Done },
			want:    domain.ErrState,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			j := job(t)
			if tt.prepare != nil {
				tt.prepare(j)
			}
			before := *j
			token := uuid.New()
			err := j.Claim(token, tt.at, time.Minute)
			if !errors.Is(err, tt.want) {
				t.Fatalf("unexpected claim: %v", err)
			}
			if tt.want != nil {
				if !reflect.DeepEqual(before, *j) {
					t.Fatal("failed claim changed job")
				}
				return
			}
			if j.Status != Processing || j.LeaseToken == nil || *j.LeaseToken != token || j.Attempts != before.Attempts+1 || j.Version != before.Version+1 {
				t.Fatal("claim did not establish a new lease")
			}
		})
	}
}

func TestJobComplete(t *testing.T) {
	for _, tt := range []struct {
		name    string
		stale   bool
		expired bool
		want    error
	}{
		{name: "owned lease"},
		{
			name:  "stale token",
			stale: true,
			want:  domain.ErrConflict,
		},
		{
			name:    "expired token",
			expired: true,
			want:    domain.ErrConflict,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			j := job(t)
			token := uuid.New()
			if err := j.Claim(token, testTime, time.Minute); err != nil {
				t.Fatal(err)
			}
			before := *j
			at := testTime.Add(time.Second)
			if tt.stale {
				token = uuid.New()
			}
			if tt.expired {
				at = testTime.Add(time.Minute)
			}
			err := j.Complete(token, at)
			if !errors.Is(err, tt.want) {
				t.Fatalf("unexpected completion: %v", err)
			}
			if tt.want != nil {
				if !reflect.DeepEqual(before, *j) {
					t.Fatal("rejected completion changed job")
				}
				return
			}
			if j.Status != Done || j.LeaseToken != nil || j.LeaseUntil != nil || j.NextAttemptAt != nil || j.LastError != nil {
				t.Fatal("completion did not clear lease and retry state")
			}
		})
	}
}

func TestJobRetry(t *testing.T) {
	for _, tt := range []struct {
		name  string
		code  string
		delay time.Duration
		want  error
	}{
		{
			"retry",
			"FILE_UNAVAILABLE",
			time.Minute,
			nil,
		},
		{
			"past retry",
			"FILE_UNAVAILABLE",
			-time.Second,
			domain.ErrInvalid,
		},
		{
			"invalid reason",
			"unstructured failure",
			time.Minute,
			domain.ErrInvalid,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			j := job(t)
			token := uuid.New()
			if err := j.Claim(token, testTime, time.Minute); err != nil {
				t.Fatal(err)
			}
			before := *j
			err := j.Retry(token, testTime, testTime.Add(tt.delay), tt.code)
			if !errors.Is(err, tt.want) {
				t.Fatalf("unexpected retry: %v", err)
			}
			if tt.want != nil {
				if !reflect.DeepEqual(before, *j) {
					t.Fatal("rejected retry changed job")
				}
				return
			}
			if j.Status != Pending || j.LeaseToken != nil || j.LeaseUntil != nil || j.LastError == nil || *j.LastError != tt.code || j.NextAttemptAt == nil || !j.NextAttemptAt.Equal(testTime.Add(tt.delay)) {
				t.Fatal("retry did not preserve its reason and schedule")
			}
		})
	}
}

func TestJobSchedule(t *testing.T) {
	for _, tt := range []struct {
		name          string
		status        Status
		differentFile bool
		want          error
	}{
		{
			"pending",
			Pending,
			false,
			nil,
		},
		{
			"reopen completed",
			Done,
			false,
			nil,
		},
		{
			"keep processing",
			Processing,
			false,
			nil,
		},
		{
			"changed file binding",
			Pending,
			true,
			domain.ErrConflict,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			j := job(t)
			file := uuid.New()
			stored := file
			j.FileID = &stored
			if tt.status == Processing {
				if err := j.Claim(uuid.New(), testTime, time.Minute); err != nil {
					t.Fatal(err)
				}
			} else {
				j.Status = tt.status
			}
			before := *j
			if tt.differentFile {
				file = uuid.New()
			}
			err := j.Schedule(&file, testTime)
			if !errors.Is(err, tt.want) {
				t.Fatalf("unexpected reschedule: %v", err)
			}
			if tt.want != nil {
				if !reflect.DeepEqual(before, *j) {
					t.Fatal("rejected scheduling changed job")
				}
				return
			}
			want := tt.status
			if want == Done {
				want = Pending
			}
			if j.Status != want || j.Version != before.Version+1 {
				t.Fatal("scheduling changed processing ownership or failed to reopen job")
			}
		})
	}
}
