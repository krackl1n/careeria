package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/file/internal/domain/cleanup"
	"github.com/krackl1n/careeria/services/file/internal/domain/content"
	"github.com/krackl1n/careeria/services/file/internal/domain/file"
	"github.com/krackl1n/careeria/services/file/internal/domain/uploadsession"
	"github.com/krackl1n/careeria/services/file/internal/usecase/apperr"
)

func TestRunBatch(t *testing.T) {
	for _, tc := range []struct {
		name         string
		storageError bool
		notEmpty     bool
		stolen       bool
	}{
		{name: "delete all versions"},
		{name: "storage retry exhaustion", storageError: true},
		{name: "late write requires another purge", notEmpty: true},
		{name: "stale worker cannot mark file deleted", stolen: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorkflow(t)
			u := w.begin(t)
			_, err := w.upload.CancelUpload(t.Context(), w.caller, u.Session.ID, u.Session.Version, u.File.Version)
			requireError(t, err, nil)
			var jobID uuid.UUID
			err = w.d.client.Executor(t.Context()).QueryRow(t.Context(), `SELECT id FROM public.file_cleanup_jobs WHERE file_id=$1`, u.File.ID).Scan(&jobID)
			requireError(t, err, nil)
			w.clock.Advance(time.Hour + time.Minute)
			if tc.storageError {
				w.external.purgeErr = errors.New("object storage unavailable")
			}
			if tc.notEmpty {
				w.external.purgeEmpty = false
			}
			if tc.stolen {
				w.external.onPurge = func() {
					_, err := w.d.client.Executor(t.Context()).Exec(t.Context(), `UPDATE public.file_cleanup_jobs SET lease_token=$2,version=version+1 WHERE id=$1`, jobID, uuid.New())
					requireError(t, err, nil)
				}
			}
			count, err := w.cleanup.RunBatch(t.Context())
			if tc.stolen {
				requireApp(t, err, apperr.Aborted)
				current, err := w.d.files.GetByID(t.Context(), u.File.ID)
				requireError(t, err, nil)
				if current.State != file.Deleting {
					t.Fatal("stale worker marked file deleted")
				}
				return
			}
			if tc.storageError || tc.notEmpty {
				if err == nil || count != 0 {
					t.Fatal(count, err)
				}
				j, err := w.d.jobs.GetByID(t.Context(), jobID)
				requireError(t, err, nil)
				if j.State != cleanup.Retry || j.Attempts != 1 {
					t.Fatalf("retry = %#v", j)
				}
				if tc.storageError {
					count, err = w.cleanup.RunBatch(t.Context())
					requireError(t, err, nil)
					if count != 0 || w.external.purged != 1 {
						t.Fatal("retry ran before next attempt")
					}
					for range 2 {
						w.clock.Advance(time.Second)
						_, err = w.cleanup.RunBatch(t.Context())
						if err == nil {
							t.Fatal("failed storage returned success")
						}
					}
					j, err = w.d.jobs.GetByID(t.Context(), jobID)
					requireError(t, err, nil)
					if j.State != cleanup.Failed || j.Attempts != 3 {
						t.Fatalf("exhausted = %#v", j)
					}
				} else {
					w.external.purgeEmpty = true
					w.clock.Advance(time.Second)
					count, err = w.cleanup.RunBatch(t.Context())
					requireError(t, err, nil)
					if count != 1 {
						t.Fatal(count)
					}
				}
				return
			}
			requireError(t, err, nil)
			if count != 1 {
				t.Fatal(count)
			}
			current, err := w.d.files.GetByID(t.Context(), u.File.ID)
			requireError(t, err, nil)
			j, err := w.d.jobs.GetByID(t.Context(), jobID)
			requireError(t, err, nil)
			if current.State != file.Deleted || j.State != cleanup.Succeeded {
				t.Fatalf("cleanup = %s/%s", current.State, j.State)
			}
		})
	}
}

func TestExpireUploads(t *testing.T) {
	for _, tc := range []struct {
		name    string
		release bool
	}{{"open uploads", false}, {"released pending binding", true}} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorkflow(t)
			a := w.begin(t)
			b := w.begin(t)
			ready := w.ready(t)
			if tc.release {
				_, _, err := w.binding.ReleaseBinding(t.Context(), w.caller, a.File.ID, a.Binding.ID, uuid.New(), a.File.Version, a.Binding.Version)
				requireError(t, err, nil)
			}
			w.clock.Advance(time.Hour + time.Minute)
			count, err := w.cleanup.ExpireUploads(t.Context())
			requireError(t, err, nil)
			if count != 2 {
				t.Fatal(count)
			}
			for _, id := range []uuid.UUID{a.Session.ID, b.Session.ID} {
				session, err := w.d.sessions.GetByID(t.Context(), id)
				requireError(t, err, nil)
				if session.State != uploadsession.Expired {
					t.Fatal(session.State)
				}
			}
			count, err = w.cleanup.RunBatch(t.Context())
			requireError(t, err, nil)
			if count != 2 {
				t.Fatal(count)
			}
			current, err := w.d.files.GetByID(t.Context(), ready.File.ID)
			requireError(t, err, nil)
			if current.State != file.Ready {
				t.Fatal("completed upload was expired")
			}
		})
	}
}

func TestReconcileUploads(t *testing.T) {
	for _, tc := range []struct {
		name       string
		completion bool
	}{{"initialization", false}, {"completion", true}} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorkflow(t)
			var id uuid.UUID
			if tc.completion {
				u := w.begin(t)
				id = u.Session.ID
				w.external.completeErr = errors.New("lost completion response")
				_, err := w.upload.CompleteUpload(t.Context(), w.caller, id, u.Session.Version, u.File.Version)
				requireApp(t, err, apperr.Unavailable)
				w.external.completeErr = nil
			} else {
				op := uuid.New()
				w.external.beginErr = errors.New("lost initialization response")
				_, _, err := w.upload.BeginUpload(t.Context(), w.caller, op, uuid.New(), "resume", "resume.pdf", "resume_version", uuid.New(), content.Declaration{})
				requireApp(t, err, apperr.Unavailable)
				u, err := w.upload.GetUploadOperation(t.Context(), w.caller, op)
				requireError(t, err, nil)
				id = u.Session.ID
				w.external.beginErr = nil
			}
			w.clock.Advance(2 * time.Minute)
			count, err := w.cleanup.ReconcileUploads(t.Context())
			requireError(t, err, nil)
			if count != 1 {
				t.Fatal(count)
			}
			u, err := w.upload.GetUpload(t.Context(), w.caller, id)
			requireError(t, err, nil)
			if tc.completion {
				if u.Session.State != uploadsession.Completed || u.File.State != file.Checking {
					t.Fatal(u)
				}
			} else {
				if u.Session.State != uploadsession.Uploading || !u.Session.LastUploadURLExpiresAt.IsZero() {
					t.Fatal("reconciliation issued an unrecorded write grant")
				}
			}
		})
	}
}

func TestRecoverExpired(t *testing.T) {
	for _, tc := range []struct {
		name  string
		maxed bool
	}{{"retry", false}, {"attempt limit", true}} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorkflow(t)
			w.clock.Advance(-2 * time.Hour)
			u := w.begin(t)
			_, err := w.upload.CancelUpload(t.Context(), w.caller, u.Session.ID, u.Session.Version, u.File.Version)
			requireError(t, err, nil)
			claimTime := time.Now().UTC().Add(-2 * time.Minute).Truncate(time.Microsecond)
			var jobID uuid.UUID
			err = w.d.tx.Do(t.Context(), func(ctx context.Context) error {
				jobs, err := w.d.jobs.LockDue(ctx, claimTime, 10)
				if err != nil {
					return err
				}
				if len(jobs) != 1 {
					t.Fatalf("jobs = %d", len(jobs))
				}
				j := jobs[0]
				jobID = j.ID
				if tc.maxed {
					j.Attempts = 2
				}
				if err := j.Claim(uuid.New(), time.Second, claimTime); err != nil {
					return err
				}
				return w.d.jobs.SaveClaims(ctx, jobs)
			})
			requireError(t, err, nil)
			w.clock.Advance(2 * time.Hour)
			count, err := w.cleanup.RecoverExpired(t.Context())
			requireError(t, err, nil)
			if count != 1 {
				t.Fatal(count)
			}
			j, err := w.d.jobs.GetByID(t.Context(), jobID)
			requireError(t, err, nil)
			want := cleanup.Retry
			if tc.maxed {
				want = cleanup.Failed
			}
			if j.State != want || j.LeaseToken != uuid.Nil || j.LastErrorCode != "LEASE_EXPIRED" {
				t.Fatalf("recovered = %#v", j)
			}
		})
	}
}
