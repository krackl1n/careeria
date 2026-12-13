package repository_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/communication/internal/domain/attachmentcleanup"
	"github.com/krackl1n/careeria/services/communication/internal/integrations/cleanupretry"
	"github.com/krackl1n/careeria/services/communication/internal/usecase/apperr"
	cleanupservice "github.com/krackl1n/careeria/services/communication/internal/usecase/attachmentcleanup"
)

type countedJobs struct {
	target  cleanupservice.JobRepository
	locks   int
	updates int
}

func (c *countedJobs) LockDue(ctx context.Context, now time.Time, limit int) ([]*attachmentcleanup.Job, error) {
	c.locks++
	return c.target.LockDue(ctx, now, limit)
}

func (c *countedJobs) LockExpired(ctx context.Context, now time.Time, limit int) ([]*attachmentcleanup.Job, error) {
	return c.target.LockExpired(ctx, now, limit)
}

func (c *countedJobs) UpdateMany(ctx context.Context, jobs []*attachmentcleanup.Job, versions []int64) error {
	c.updates++
	return c.target.UpdateMany(ctx, jobs, versions)
}

func TestAttachmentCleanupRunBatchService(t *testing.T) {
	for _, tt := range []struct {
		name  string
		files int
	}{
		{"one", 1},
		{"five", 5},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newServiceFixture(t)
			c, owner, _ := f.context(t)
			files := make([]uuid.UUID, tt.files)
			for i := range files {
				files[i] = uuid.New()
			}
			_, sent, version := f.send(t, c, owner, "", files)
			_, _, err := f.messaging.DeleteMessage(t.Context(), owner, c.ID, sent.Message.ID, version, sent.Message.Version)
			requireError(t, err, nil)
			counter := &countedJobs{target: f.db.jobs}
			schedule, err := cleanupretry.New(cleanupretry.Config{InitialDelay: time.Second, MaxDelay: time.Minute})
			requireError(t, err, nil)
			worker, err := cleanupservice.NewService(
				counter,
				f.db.tx,
				f.files,
				f.clock,
				testIDs{},
				schedule,
				cleanupservice.Config{BatchSize: 10, Lease: time.Minute, OperationTimeout: time.Second, MaxAttempts: 3},
			)
			requireError(t, err, nil)
			done, err := worker.RunBatch(t.Context())
			requireError(t, err, nil)
			if done != tt.files || counter.locks != 1 || counter.updates != 2 {
				t.Fatalf("batch result %d, locks %d, updates %d", done, counter.locks, counter.updates)
			}

			f.files.mu.Lock()
			released := len(f.files.released)
			f.files.mu.Unlock()
			if released != tt.files {
				t.Fatal("bindings retained after cleanup")
			}

			done, err = worker.RunBatch(t.Context())
			requireError(t, err, nil)
			if done != 0 {
				t.Fatal("successful cleanup repeated")
			}
		})
	}
}

func TestAttachmentCleanupRetryService(t *testing.T) {
	for _, tt := range []struct {
		name    string
		recover bool
	}{
		{"dependency recovers", true},
		{"attempts exhausted", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newServiceFixture(t)
			c, owner, _ := f.context(t)
			_, sent, version := f.send(t, c, owner, "", []uuid.UUID{uuid.New()})
			_, _, err := f.messaging.DeleteMessage(t.Context(), owner, c.ID, sent.Message.ID, version, sent.Message.Version)
			requireError(t, err, nil)
			f.files.releaseErr = errors.New("file service offline")
			_, err = f.cleanup.RunBatch(t.Context())
			requireCategory(t, err, apperr.Unavailable)
			if tt.recover {
				f.files.releaseErr = nil
			}

			f.clock.Advance(time.Minute)
			for i := range 2 {
				done, err := f.cleanup.RunBatch(t.Context())
				if tt.recover {
					requireError(t, err, nil)
					if i == 0 && done != 1 {
						t.Fatal("retry did not complete")
					}

					break
				}

				requireCategory(t, err, apperr.Unavailable)
				f.clock.Advance(time.Minute)
			}

			var state string
			var attempts int
			requireError(
				t,
				f.db.client.Executor(t.Context()).QueryRow(t.Context(), `SELECT state,attempts FROM public.attachment_cleanup_jobs`).Scan(&state, &attempts),
				nil,
			)
			if tt.recover {
				if state != "SUCCEEDED" || attempts != 2 {
					t.Fatal("recovered cleanup differs")
				}
			} else if state != "FAILED" || attempts != 3 {
				t.Fatal("retry policy was not enforced")
			}
		})
	}
}

func TestAttachmentCleanupRecoverExpiredService(t *testing.T) {
	for _, name := range []string{"crashed worker retains stable release key"} {
		t.Run(name, func(t *testing.T) {
			f := newServiceFixture(t)
			c, owner, _ := f.context(t)
			_, sent, version := f.send(t, c, owner, "", []uuid.UUID{uuid.New()})
			_, _, err := f.messaging.DeleteMessage(t.Context(), owner, c.ID, sent.Message.ID, version, sent.Message.Version)
			requireError(t, err, nil)
			var key uuid.UUID
			requireError(t, f.db.tx.Do(t.Context(), func(ctx context.Context) error {
				jobs, err := f.db.jobs.LockDue(ctx, f.clock.Now(), 10)
				if err != nil {
					return err
				}

				key = jobs[0].ReleaseOperationID
				versions := []int64{jobs[0].Version}
				if err := jobs[0].Claim(uuid.New(), time.Minute, f.clock.Now()); err != nil {
					return err
				}

				return f.db.jobs.UpdateMany(ctx, jobs, versions)
			}), nil)
			f.clock.Advance(time.Minute)
			count, err := f.cleanup.RecoverExpired(t.Context())
			requireError(t, err, nil)
			if count != 1 {
				t.Fatal("expired claim was lost")
			}

			f.clock.Advance(time.Minute)
			done, err := f.cleanup.RunBatch(t.Context())
			requireError(t, err, nil)
			if done != 1 {
				t.Fatal("recovered job did not finish")
			}

			var stored uuid.UUID
			requireError(
				t,
				f.db.client.Executor(t.Context()).QueryRow(t.Context(), `SELECT release_operation_id FROM public.attachment_cleanup_jobs`).Scan(&stored),
				nil,
			)
			if key != stored {
				t.Fatal("recovery changed idempotency key")
			}
		})
	}
}
