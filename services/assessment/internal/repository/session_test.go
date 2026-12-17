package repository_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/evaluation"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/session"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func TestSessionUpdate(t *testing.T) {
	for _, tc := range []struct {
		name           string
		stale, foreign bool
		want           error
	}{
		{name: "finalize"}, {name: "stale version", stale: true, want: domain.ErrVersionConflict}, {name: "candidate scope immutable", foreign: true, want: domain.ErrVersionConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			source := d.published(t, false)
			current := d.started(t, source, nil)
			expected := current.Version
			requireError(t, current.Finalize(d.now), nil)
			if tc.stale {
				expected--
				current.Version = expected + 1
			}
			if tc.foreign {
				current.CandidateID = uuid.New()
			}
			err := d.tx.Do(t.Context(), func(ctx context.Context) error { return d.sessions.Update(ctx, current, expected) })
			requireError(t, err, tc.want)
			stored, err := d.sessions.GetByID(t.Context(), current.ID)
			requireError(t, err, nil)
			want := session.Submitted
			if tc.want != nil {
				want = session.InProgress
			}
			if stored.Status != want {
				t.Fatalf("status=%s want=%s", stored.Status, want)
			}
		})
	}
}

func TestSessionEvaluationEvidenceRollback(t *testing.T) {
	for _, name := range []string{"foreign evidence cannot leave an evaluated session"} {
		t.Run(name, func(t *testing.T) {
			d := newDatabase(t)
			source := d.published(t, false)
			current := d.started(t, source, nil)
			expected := current.Version
			requireError(t, current.Finalize(d.now), nil)
			requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error { return d.sessions.Update(ctx, current, expected) }), nil)
			expected = current.Version
			result, err := evaluation.New(current.ID, source.ID, current.Version, 10000, true, "v1", []uuid.UUID{uuid.New()}, nil, d.now)
			requireError(t, err, nil)
			requireError(t, current.ApplyEvaluation(source, result, d.now), nil)
			requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error { return d.sessions.Update(ctx, current, expected) }), repository.ErrInvalid)
			stored, err := d.sessions.GetByID(t.Context(), current.ID)
			requireError(t, err, nil)
			if stored.Status != session.Submitted || stored.Result != nil || stored.Version != expected {
				t.Fatal("partial evaluation survived rollback")
			}
		})
	}
}

func TestSessionConcurrentUpdate(t *testing.T) {
	for _, name := range []string{"finalize and submission share the session CAS"} {
		t.Run(name, func(t *testing.T) {
			d := newDatabase(t)
			source := d.published(t, false)
			current := d.started(t, source, nil)
			finalized, submitted := *current, *current
			requireError(t, finalized.Finalize(d.now), nil)
			requireError(t, submitted.RecordSubmission(d.now), nil)
			start := make(chan struct{})
			results := make(chan error, 2)
			for _, entity := range []*session.Session{&finalized, &submitted} {
				go func() {
					<-start
					results <- d.tx.Do(t.Context(), func(ctx context.Context) error { return d.sessions.Update(ctx, entity, current.Version) })
				}()
			}
			close(start)
			successes, conflicts := 0, 0
			for range 2 {
				err := <-results
				if err == nil {
					successes++
				} else {
					requireError(t, err, domain.ErrVersionConflict)
					conflicts++
				}
			}
			if successes != 1 || conflicts != 1 {
				t.Fatalf("successes=%d conflicts=%d", successes, conflicts)
			}
			got, err := d.sessions.GetByID(t.Context(), current.ID)
			requireError(t, err, nil)
			if got.Version != current.Version+1 {
				t.Fatalf("version=%d", got.Version)
			}
		})
	}
}
