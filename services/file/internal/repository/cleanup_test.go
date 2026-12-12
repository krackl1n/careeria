package repository_test

import (
	"context"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
	"github.com/krackl1n/careeria/services/file/internal/domain/cleanup"
)

func TestCleanupCreate(t *testing.T) {
	for _, tc := range []struct {
		name          string
		duplicateFile bool
	}{{"operation uniqueness", false}, {"one live job per file", true}} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			j := d.storedJob(t)
			got, err := d.jobs.GetByID(t.Context(), j.ID)
			requireError(t, err, nil)
			if !reflect.DeepEqual(got, j) {
				t.Fatalf("job = %#v, want %#v", got, j)
			}
			id, err := d.jobs.FindCleanupOperation(t.Context(), j.OperationID)
			requireError(t, err, nil)
			if id != j.ID {
				t.Fatalf("operation points to %s", id)
			}
			otherFile := d.storedFile(t)
			duplicate, err := cleanup.New(uuid.New(), otherFile.ID, j.OperationID, "UNREFERENCED", d.now, d.now)
			requireError(t, err, nil)
			if tc.duplicateFile {
				duplicate.FileID = j.FileID
				duplicate.OperationID = uuid.New()
			}
			requireError(t, d.jobs.Create(t.Context(), duplicate), domain.ErrAlreadyExists)
		})
	}
}

func TestCleanupSaveClaims(t *testing.T) {
	for _, tc := range []struct {
		name     string
		conflict bool
	}{{"batch", false}, {"rollback partial batch", true}} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			a := d.storedJob(t)
			b := d.storedJob(t)
			requireError(t, a.Claim(uuid.New(), time.Minute, d.now), nil)
			requireError(t, b.Claim(uuid.New(), time.Minute, d.now), nil)
			if tc.conflict {
				b.ID = uuid.New()
			}
			err := d.tx.Do(t.Context(), func(ctx context.Context) error { return d.jobs.SaveClaims(ctx, []*cleanup.Job{a, b}) })
			if tc.conflict {
				requireError(t, err, domain.ErrConflict)
				got, err := d.jobs.GetByID(t.Context(), a.ID)
				requireError(t, err, nil)
				if got.State != cleanup.Pending || got.Version != 1 {
					t.Fatalf("partial batch committed: %#v", got)
				}
				return
			}
			requireError(t, err, nil)
			for _, j := range []*cleanup.Job{a, b} {
				got, err := d.jobs.GetByID(t.Context(), j.ID)
				requireError(t, err, nil)
				if !reflect.DeepEqual(got, j) {
					t.Fatalf("job = %#v, want %#v", got, j)
				}
			}
		})
	}
}

func TestCleanupLockDue(t *testing.T) {
	for _, limit := range []int{1, 2} {
		t.Run(fmt.Sprint(limit), func(t *testing.T) {
			d := newDatabase(t)
			for range limit * 2 {
				d.storedJob(t)
			}
			locked := make(chan []*cleanup.Job, 1)
			release := make(chan struct{})
			done := make(chan error, 1)
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			go func() {
				done <- d.tx.Do(ctx, func(txCtx context.Context) error {
					jobs, err := d.jobs.LockDue(txCtx, d.now, limit)
					if err != nil {
						return err
					}
					locked <- jobs
					select {
					case <-release:
					case <-ctx.Done():
						return ctx.Err()
					}
					for _, j := range jobs {
						if err := j.Claim(uuid.New(), time.Minute, d.now); err != nil {
							return err
						}
					}
					return d.jobs.SaveClaims(txCtx, jobs)
				})
			}()
			var first []*cleanup.Job
			select {
			case first = <-locked:
			case err := <-done:
				t.Fatalf("first worker: %v", err)
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			err := d.tx.Do(ctx, func(txCtx context.Context) error {
				second, err := d.jobs.LockDue(txCtx, d.now, limit)
				if err != nil {
					return err
				}
				if len(first) != limit || len(second) != limit {
					return fmt.Errorf("claimed %d and %d jobs, want %d each", len(first), len(second), limit)
				}
				for _, a := range first {
					for _, b := range second {
						if a.ID == b.ID {
							return fmt.Errorf("job claimed twice: %s", a.ID)
						}
					}
				}
				for _, j := range second {
					if err := j.Claim(uuid.New(), time.Minute, d.now); err != nil {
						return err
					}
				}
				return d.jobs.SaveClaims(txCtx, second)
			})
			close(release)
			requireError(t, err, nil)
			requireError(t, <-done, nil)
		})
	}
}

func TestCleanupSaveLeased(t *testing.T) {
	for _, tc := range []struct {
		name       string
		wrongToken bool
		expired    bool
		retry      bool
	}{
		{name: "succeed"}, {name: "wrong token", wrongToken: true}, {name: "expired without takeover", expired: true}, {name: "retry", retry: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			j := d.storedJob(t)
			lease := time.Minute
			if tc.expired {
				lease = time.Millisecond
			}
			token := uuid.New()
			requireError(t, j.Claim(token, lease, d.now), nil)
			requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error { return d.jobs.SaveClaims(ctx, []*cleanup.Job{j}) }), nil)
			if tc.expired {
				time.Sleep(2 * time.Millisecond)
			}
			if tc.retry {
				requireError(t, j.RetryAfter(token, "STORAGE_UNAVAILABLE", d.now.Add(time.Minute), 3, d.now), nil)
			} else {
				requireError(t, j.Succeed(token, d.now), nil)
			}
			if tc.wrongToken {
				token = uuid.New()
			}
			err := d.jobs.SaveLeased(t.Context(), j, 2, token)
			if tc.wrongToken || tc.expired {
				requireError(t, err, domain.ErrLeaseLost)
				return
			}
			requireError(t, err, nil)
			got, err := d.jobs.GetByID(t.Context(), j.ID)
			requireError(t, err, nil)
			if !reflect.DeepEqual(got, j) {
				t.Fatalf("job = %#v, want %#v", got, j)
			}
			requireError(t, d.jobs.SaveLeased(t.Context(), j, 2, token), domain.ErrLeaseLost)
		})
	}
}

func TestCleanupSaveExpired(t *testing.T) {
	for _, maxAttempts := range []int{1, 3} {
		t.Run(fmt.Sprint(maxAttempts), func(t *testing.T) {
			d := newDatabase(t)
			jobs := []*cleanup.Job{d.storedJob(t), d.storedJob(t)}
			for _, j := range jobs {
				requireError(t, j.Claim(uuid.New(), time.Millisecond, d.now), nil)
			}
			requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error { return d.jobs.SaveClaims(ctx, jobs) }), nil)
			stale := *jobs[0]
			oldToken := stale.LeaseToken
			time.Sleep(2 * time.Millisecond)
			now := time.Now().UTC().Truncate(time.Microsecond)
			requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error {
				expired, err := d.jobs.LockExpired(ctx, now, 10)
				if err != nil {
					return err
				}
				if len(expired) != 2 {
					return fmt.Errorf("expired jobs = %d", len(expired))
				}
				for _, j := range expired {
					if err := j.RecoverExpired(now.Add(time.Minute), maxAttempts, now); err != nil {
						return err
					}
				}
				return d.jobs.SaveExpired(ctx, expired)
			}), nil)
			got, err := d.jobs.GetByID(t.Context(), jobs[0].ID)
			requireError(t, err, nil)
			want := cleanup.Retry
			if maxAttempts == 1 {
				want = cleanup.Failed
			}
			if got.State != want || got.LastErrorCode != "LEASE_EXPIRED" || got.LeaseToken != uuid.Nil || got.Version != 3 {
				t.Fatalf("recovered job = %#v", got)
			}
			requireError(t, stale.Succeed(oldToken, d.now), nil)
			requireError(t, d.jobs.SaveLeased(t.Context(), &stale, 2, oldToken), domain.ErrLeaseLost)
		})
	}
}
