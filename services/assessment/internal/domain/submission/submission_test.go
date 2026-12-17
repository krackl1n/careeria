package submission_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/assessmenttype"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
	"github.com/krackl1n/careeria/services/assessment/internal/testutil"
)

func TestNew(t *testing.T) {
	for _, tc := range []struct {
		name, language, code string
		late, foreign        bool
		want                 error
	}{
		{name: "preserves source", language: "go", code: "  package main\n"}, {name: "unsupported language", language: "rust", code: "code", want: domain.ErrUnsupportedLanguage},
		{name: "empty source", language: "go", want: domain.ErrInvalid}, {name: "deadline equality", language: "go", code: "code", late: true, want: domain.ErrExpired},
		{name: "foreign task", language: "go", code: "code", foreign: true, want: domain.ErrNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := testutil.Published(t, testutil.StrictPolicy(t), assessmenttype.PracticalCode, 1)
			current := testutil.Started(t, source, nil)
			now := testutil.Now.Add(2 * time.Minute)
			if tc.late {
				now = current.ExpiresAt
			}
			taskID := source.Tasks[0].ID()
			if tc.foreign {
				taskID = uuid.New()
			}
			before := *current
			got, err := submission.New(uuid.New(), uuid.New(), current, source, taskID, tc.language, tc.code, now)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v want=%v", err, tc.want)
			}
			if !reflect.DeepEqual(before, *current) {
				t.Fatal("submission constructor mutated session")
			}
			if err == nil && (got.SourceCode != tc.code || got.Status != submission.Pending || got.Version != 1) {
				t.Fatalf("submission=%+v", got)
			}
		})
	}
}

func TestMarkRunning(t *testing.T) {
	for _, tc := range []struct {
		name    string
		status  submission.Status
		foreign bool
		want    error
	}{
		{name: "pending", status: submission.Pending}, {name: "replayed ack", status: submission.Running}, {name: "late ack after result", status: submission.Passed},
		{name: "wrong operation", status: submission.Pending, foreign: true, want: domain.ErrOperationMismatch},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := testutil.Published(t, testutil.StrictPolicy(t), assessmenttype.PracticalCode, 1)
			current := testutil.Started(t, source, nil)
			attempt := testutil.Attempt(t, current, source, 0, testutil.Now.Add(2*time.Minute), tc.status)
			before := *attempt
			op := attempt.RunnerOperationID
			if tc.foreign {
				op = uuid.New()
			}
			err := attempt.MarkRunning(op, testutil.Now.Add(3*time.Minute))
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v", err)
			}
			if tc.status != submission.Pending || err != nil {
				if !reflect.DeepEqual(before, *attempt) {
					t.Fatal("replay or failure changed submission")
				}
			} else if attempt.Status != submission.Running || attempt.Version != before.Version+1 {
				t.Fatal("missing running transition")
			}
		})
	}
}

func TestComplete(t *testing.T) {
	for _, tc := range []struct {
		name                     string
		prior, result            submission.Status
		foreign, metricsConflict bool
		want                     error
	}{
		{name: "result before ack", prior: submission.Pending, result: submission.Passed}, {name: "running result", prior: submission.Running, result: submission.Timeout},
		{name: "duplicate", prior: submission.Passed, result: submission.Passed}, {name: "conflicting status", prior: submission.Passed, result: submission.Failed, want: domain.ErrResultConflict},
		{name: "conflicting metrics", prior: submission.Passed, result: submission.Passed, metricsConflict: true, want: domain.ErrResultConflict},
		{name: "wrong operation", prior: submission.Pending, result: submission.Passed, foreign: true, want: domain.ErrOperationMismatch},
		{name: "nonterminal result", prior: submission.Pending, result: submission.Running, want: domain.ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := testutil.Published(t, testutil.StrictPolicy(t), assessmenttype.PracticalCode, 1)
			current := testutil.Started(t, source, nil)
			attempt := testutil.Attempt(t, current, source, 0, testutil.Now.Add(2*time.Minute), tc.prior)
			if err := current.Expire(current.ExpiresAt); err != nil {
				t.Fatal(err)
			}
			sessionBefore := *current
			before := *attempt
			op := attempt.RunnerOperationID
			if tc.foreign {
				op = uuid.New()
			}
			metrics := submission.Metrics{}
			if tc.metricsConflict {
				zero := int64(0)
				var err error
				metrics, err = submission.NewMetrics(&zero, nil)
				if err != nil {
					t.Fatal(err)
				}
			}
			err := attempt.Complete(op, tc.result, metrics, current.ExpiresAt.Add(time.Minute))
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v want=%v", err, tc.want)
			}
			if !reflect.DeepEqual(sessionBefore, *current) {
				t.Fatal("late result resurrected session")
			}
			if err != nil || tc.prior.Terminal() {
				if !reflect.DeepEqual(before, *attempt) {
					t.Fatal("replay or failure changed result")
				}
			} else if attempt.Status != tc.result || attempt.Version != before.Version+1 {
				t.Fatal("missing terminal transition")
			}
		})
	}
}

func TestNewMetrics(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value *int64
		want  error
	}{
		{name: "missing"}, {name: "zero", value: new(int64)}, {name: "negative", value: func() *int64 { v := int64(-1); return &v }(), want: domain.ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, err := submission.NewMetrics(tc.value, tc.value)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v", err)
			}
			if err != nil {
				return
			}
			value, present := m.ExecutionTimeMS()
			if present != (tc.value != nil) || value != 0 {
				t.Fatal("metrics lost presence")
			}
			if tc.value != nil {
				*tc.value = 99
				v, _ := m.PeakMemoryBytes()
				if v != 0 {
					t.Fatal("metrics aliased caller pointer")
				}
			}
		})
	}
}
