package repository_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
)

func TestSubmissionUpdate(t *testing.T) {
	for _, tc := range []struct {
		name                    string
		foreignOperation, stale bool
		want                    error
	}{
		{name: "running"}, {name: "operation id immutable", foreignOperation: true, want: domain.ErrVersionConflict}, {name: "stale CAS", stale: true, want: domain.ErrVersionConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			source := d.published(t, false)
			current := d.started(t, source, nil)
			attempt := d.pending(t, current, source)
			expected := attempt.Version
			requireError(t, attempt.MarkRunning(attempt.RunnerOperationID, d.now), nil)
			if tc.foreignOperation {
				attempt.RunnerOperationID = uuid.New()
			}
			if tc.stale {
				expected = 2
				attempt.Version = 3
			}
			err := d.tx.Do(t.Context(), func(ctx context.Context) error { return d.submissions.Update(ctx, attempt, expected) })
			requireError(t, err, tc.want)
			got, err := d.submissions.GetByID(t.Context(), current.ID, attempt.ID)
			requireError(t, err, nil)
			if tc.want == nil && got.Status != submission.Running {
				t.Fatal("running status not saved")
			}
			if tc.want != nil && got.Status != submission.Pending {
				t.Fatal("failure modified submission")
			}
			_, err = d.submissions.GetByID(t.Context(), uuid.New(), attempt.ID)
			requireError(t, err, domain.ErrNotFound)
		})
	}
}
func TestSubmissionListLatest(t *testing.T) {
	for _, name := range []string{"created timestamp and UUID order"} {
		t.Run(name, func(t *testing.T) {
			d := newDatabase(t)
			source := d.published(t, false)
			current := d.started(t, source, nil)
			first := d.pending(t, current, source)
			second := d.pending(t, current, source)
			want := first.ID
			if second.ID.String() > first.ID.String() {
				want = second.ID
			}
			attempts, err := d.submissions.ListLatest(t.Context(), current.ID)
			requireError(t, err, nil)
			if len(attempts) != 1 || attempts[0].ID != want {
				t.Fatalf("latest=%+v want=%s", attempts, want)
			}
		})
	}
}

func TestSubmissionCreateAfterFinalize(t *testing.T) {
	for _, name := range []string{"stale submission cannot be inserted after finalize"} {
		t.Run(name, func(t *testing.T) {
			d := newDatabase(t)
			source := d.published(t, false)
			current := d.started(t, source, nil)
			attempt, err := submission.New(uuid.New(), uuid.New(), current, source, source.Tasks[0].ID(), "go", "code", d.now)
			requireError(t, err, nil)
			expected := current.Version
			requireError(t, current.Finalize(d.now), nil)
			requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error { return d.sessions.Update(ctx, current, expected) }), nil)
			requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error { return d.submissions.Create(ctx, attempt, uuid.New(), "hash") }), domain.ErrVersionConflict)
			_, err = d.submissions.GetByID(t.Context(), current.ID, attempt.ID)
			requireError(t, err, domain.ErrNotFound)
		})
	}
}
