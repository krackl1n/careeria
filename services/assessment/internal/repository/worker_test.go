package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/runnerjob"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/session"
)

func TestRunnerJobLockDue(t *testing.T) {
	for _, name := range []string{"workers skip held rows and persist claims in a batch"} {
		t.Run(name, func(t *testing.T) {
			d := newDatabase(t)
			source := d.published(t, false)
			current := d.started(t, source, nil)
			for range 3 {
				d.pending(t, current, source)
			}
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			held := make(chan uuid.UUID, 1)
			release := make(chan struct{})
			defer close(release)
			done := make(chan error, 1)
			go func() {
				done <- d.tx.Do(ctx, func(ctx context.Context) error {
					jobs, err := d.jobs.LockDue(ctx, d.now, 1)
					if err != nil {
						return err
					}
					if len(jobs) != 1 {
						return domain.ErrNotFound
					}
					held <- jobs[0].SubmissionID
					select {
					case <-release:
						return nil
					case <-ctx.Done():
						return ctx.Err()
					}
				})
			}()
			var heldID uuid.UUID
			select {
			case heldID = <-held:
			case err := <-done:
				t.Fatalf("first worker: %v", err)
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			requireError(t, d.tx.Do(ctx, func(ctx context.Context) error {
				jobs, err := d.jobs.LockDue(ctx, d.now, 10)
				if err != nil {
					return err
				}
				if len(jobs) != 2 {
					t.Errorf("second worker got %d jobs", len(jobs))
					return domain.ErrInvalid
				}
				versions := make([]int64, len(jobs))
				for i, job := range jobs {
					if job.SubmissionID == heldID {
						return domain.ErrInvalid
					}
					versions[i] = job.Version
					if err := job.Claim(uuid.New(), time.Minute, d.now); err != nil {
						return err
					}
				}
				return d.jobs.UpdateMany(ctx, jobs, versions)
			}), nil)
			release <- struct{}{}
			requireError(t, <-done, nil)
		})
	}
}
func TestRunnerJobUpdateMany(t *testing.T) {
	for _, tc := range []struct {
		name  string
		stale bool
		want  error
	}{{name: "claims"}, {name: "stale member rolls back all claims", stale: true, want: domain.ErrVersionConflict}} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			source := d.published(t, false)
			current := d.started(t, source, nil)
			for range 2 {
				d.pending(t, current, source)
			}
			err := d.tx.Do(t.Context(), func(ctx context.Context) error {
				jobs, err := d.jobs.LockDue(ctx, d.now, 10)
				if err != nil {
					return err
				}
				versions := make([]int64, len(jobs))
				for i, job := range jobs {
					versions[i] = job.Version
					if err := job.Claim(uuid.New(), time.Minute, d.now); err != nil {
						return err
					}
				}
				if tc.stale {
					versions[1] = 2
					jobs[1].Version = 3
				}
				return d.jobs.UpdateMany(ctx, jobs, versions)
			})
			requireError(t, err, tc.want)
			var count int
			err = d.client.Executor(t.Context()).QueryRow(t.Context(), "SELECT count(*) FROM public.runner_jobs WHERE status='DISPATCHING'").Scan(&count)
			requireError(t, err, nil)
			want := 2
			if tc.stale {
				want = 0
			}
			if count != want {
				t.Fatalf("claimed=%d want=%d", count, want)
			}
		})
	}
}
func TestRunnerJobLeaseRecovery(t *testing.T) {
	for _, name := range []string{"recovery fences old worker"} {
		t.Run(name, func(t *testing.T) {
			d := newDatabase(t)
			source := d.published(t, false)
			current := d.started(t, source, nil)
			attempt := d.pending(t, current, source)
			job, err := d.jobs.GetByID(t.Context(), attempt.ID)
			requireError(t, err, nil)
			token := uuid.New()
			requireError(t, job.Claim(token, time.Minute, d.now), nil)
			requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error { return d.jobs.Update(ctx, job, 1) }), nil)
			stale := *job
			later := job.LeaseUntil
			requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error {
				jobs, err := d.jobs.LockExpired(ctx, later, 10)
				if err != nil {
					return err
				}
				if len(jobs) != 1 {
					return domain.ErrNotFound
				}
				before := jobs[0].Version
				if err := jobs[0].RecoverExpired(later, 3, later); err != nil {
					return err
				}
				return d.jobs.Update(ctx, jobs[0], before)
			}), nil)
			requireError(t, stale.MarkDispatched(token, d.now), nil)
			requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error { return d.jobs.Update(ctx, &stale, 2) }), domain.ErrVersionConflict)
			got, err := d.jobs.GetByID(t.Context(), attempt.ID)
			requireError(t, err, nil)
			if got.Status != runnerjob.Retry || got.RunnerOperationID != attempt.RunnerOperationID || got.LeaseToken != uuid.Nil {
				t.Fatalf("recovered=%+v", got)
			}
		})
	}
}
func TestSessionLockExpired(t *testing.T) {
	for _, name := range []string{"batch expiry keeps domain transitions outside repository"} {
		t.Run(name, func(t *testing.T) {
			d := newDatabase(t)
			d.now = d.now.Add(-time.Hour)
			source := d.published(t, false)
			for range 3 {
				current, err := session.Assign(uuid.New(), source, uuid.New(), uuid.New(), nil, d.now.Add(time.Minute), d.now)
				requireError(t, err, nil)
				requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error { return d.sessions.Create(ctx, current, uuid.New(), "hash") }), nil)
			}
			now := time.Now().UTC().Truncate(time.Microsecond)
			requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error {
				sessions, err := d.sessions.LockExpired(ctx, now, 10)
				if err != nil {
					return err
				}
				if len(sessions) != 3 {
					return domain.ErrNotFound
				}
				versions := make([]int64, len(sessions))
				for i, current := range sessions {
					versions[i] = current.Version
					if err := current.Expire(now); err != nil {
						return err
					}
				}
				return d.sessions.UpdateMany(ctx, sessions, versions)
			}), nil)
			var count int
			err := d.client.Executor(t.Context()).QueryRow(t.Context(), "SELECT count(*) FROM public.assessment_sessions WHERE status='EXPIRED'").Scan(&count)
			requireError(t, err, nil)
			if count != 3 {
				t.Fatalf("expired=%d", count)
			}
		})
	}
}
