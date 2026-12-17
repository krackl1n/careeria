package usecase_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
	"github.com/krackl1n/careeria/services/file/internal/domain/content"
	"github.com/krackl1n/careeria/services/file/internal/domain/file"
	"github.com/krackl1n/careeria/services/file/internal/domain/uploadsession"
	"github.com/krackl1n/careeria/services/file/internal/usecase/apperr"
)

func TestBeginUpload(t *testing.T) {
	for _, tc := range []struct {
		name      string
		changed   bool
		recover   bool
		excessive bool
	}{
		{name: "replay"},
		{name: "different attributes", changed: true},
		{name: "lost initialization response", recover: true},
		{name: "URL exceeds recorded grant", excessive: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorkflow(t)
			op, owner, target := uuid.New(), uuid.New(), uuid.New()
			if tc.recover {
				w.external.beginErr = errors.New("lost response")
			}
			first, _, err := w.upload.BeginUpload(t.Context(), w.caller, op, owner, "resume", "resume.pdf", "resume_version", target, content.Declaration{})
			if tc.recover {
				requireApp(t, err, apperr.Unavailable)
				observed, err := w.upload.GetUploadOperation(t.Context(), w.caller, op)
				requireError(t, err, nil)
				if observed.Session.State != uploadsession.Initializing {
					t.Fatal(observed.Session.State)
				}
				first = observed
				w.external.beginErr = nil
			} else {
				requireError(t, err, nil)
			}
			filename := "resume.pdf"
			if tc.changed {
				filename = "other.pdf"
			}
			if tc.excessive {
				w.external.excessiveURL = true
			}
			w.external.beforeSign = func() {
				id, err := w.d.sessions.FindBeginOperation(t.Context(), w.caller.Service, op)
				requireError(t, err, nil)
				stored, err := w.d.sessions.GetByID(t.Context(), id)
				requireError(t, err, nil)
				if !stored.LastUploadURLExpiresAt.After(w.clock.Now()) {
					t.Fatal("grant was signed before persistence")
				}
			}
			replay, signed, err := w.upload.BeginUpload(t.Context(), w.caller, op, owner, "resume", filename, "resume_version", target, content.Declaration{})
			if tc.changed {
				requireApp(t, err, apperr.AlreadyExists)
				return
			}
			if tc.excessive {
				requireApp(t, err, apperr.Internal)
				return
			}
			requireError(t, err, nil)
			if replay.File.ID != first.File.ID || replay.Session.ID != first.Session.ID || replay.Binding.ID != first.Binding.ID || signed == nil {
				t.Fatal("begin replay created another upload")
			}
		})
	}
}

func TestRenewUploadURL(t *testing.T) {
	for _, tc := range []struct {
		name  string
		stale bool
	}{{"renew", false}, {"stale CAS", true}} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorkflow(t)
			u := w.begin(t)
			before := u.Session.Version
			u, _, err := w.upload.RenewUploadURL(t.Context(), w.caller, u.Session.ID, 2, before, u.File.Version)
			requireError(t, err, nil)
			if u.Session.Version != before+1 {
				t.Fatal(u.Session.Version)
			}
			expected := u.Session.Version
			if tc.stale {
				expected = before
			}
			_, _, err = w.upload.RenewUploadURL(t.Context(), w.caller, u.Session.ID, 3, expected, u.File.Version)
			if tc.stale {
				requireApp(t, err, apperr.Aborted)
			} else {
				requireError(t, err, nil)
			}
		})
	}
}

func TestCompleteUpload(t *testing.T) {
	for _, tc := range []struct {
		name   string
		lost   bool
		cancel bool
	}{{name: "pin version"}, {name: "lost completion response", lost: true}, {name: "cancellation during storage call", cancel: true}} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorkflow(t)
			u := w.begin(t)
			if tc.lost {
				w.external.completeErr = errors.New("lost response")
			}
			if tc.cancel {
				w.external.onComplete = func() {
					current, err := w.upload.GetUpload(t.Context(), w.caller, u.Session.ID)
					requireError(t, err, nil)
					_, err = w.upload.CancelUpload(t.Context(), w.caller, current.Session.ID, current.Session.Version, current.File.Version)
					requireError(t, err, nil)
				}
			}
			done, err := w.upload.CompleteUpload(t.Context(), w.caller, u.Session.ID, u.Session.Version, u.File.Version)
			if tc.cancel {
				requireApp(t, err, apperr.FailedPrecondition)
				current, err := w.upload.GetUpload(t.Context(), w.caller, u.Session.ID)
				requireError(t, err, nil)
				if current.Session.State != uploadsession.Cancelled || current.File.State != file.Deleting {
					t.Fatalf("late completion resurrected upload: %#v", current)
				}
				return
			}
			if tc.lost {
				requireApp(t, err, apperr.Unavailable)
				w.external.completeErr = nil
				pending, readErr := w.upload.GetUpload(t.Context(), w.caller, u.Session.ID)
				requireError(t, readErr, nil)
				if pending.Session.State != uploadsession.Completing {
					t.Fatal(pending.Session.State)
				}
				done, err = w.upload.CompleteUpload(t.Context(), w.caller, u.Session.ID, u.Session.Version, u.File.Version)
			}
			requireError(t, err, nil)
			if done.Session.State != uploadsession.Completed || done.File.State != file.Checking || done.File.StorageVersionID != "immutable-v1" {
				t.Fatalf("completion = %#v", done)
			}
			_, err = w.upload.CompleteUpload(t.Context(), w.caller, u.Session.ID, 1, 1)
			requireError(t, err, nil)
		})
	}
}

func TestCancelUpload(t *testing.T) {
	for _, tc := range []struct {
		name      string
		completed bool
	}{{"cancel and replay", false}, {"completed is terminal", true}} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorkflow(t)
			u := w.begin(t)
			if tc.completed {
				var err error
				u, err = w.upload.CompleteUpload(t.Context(), w.caller, u.Session.ID, u.Session.Version, u.File.Version)
				requireError(t, err, nil)
			}
			canceled, err := w.upload.CancelUpload(t.Context(), w.caller, u.Session.ID, u.Session.Version, u.File.Version)
			if tc.completed {
				requireApp(t, err, apperr.FailedPrecondition)
				return
			}
			requireError(t, err, nil)
			if canceled.Session.State != uploadsession.Cancelled || canceled.File.State != file.Deleting {
				t.Fatal(canceled)
			}
			replay, err := w.upload.CancelUpload(t.Context(), w.caller, u.Session.ID, 1, 1)
			requireError(t, err, nil)
			if replay.Session.Version != canceled.Session.Version {
				t.Fatal("replay changed session version")
			}
			w.clock.Advance(30 * time.Minute)
			n, err := w.cleanup.RunBatch(t.Context())
			requireError(t, err, nil)
			if n != 0 {
				t.Fatal("cleanup ran before issued rights expired")
			}
		})
	}
}

func TestGetUpload(t *testing.T) {
	for _, tc := range []struct {
		name    string
		foreign bool
		denied  bool
	}{{name: "authorized"}, {name: "foreign service", foreign: true}, {name: "authorization revoked", denied: true}} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorkflow(t)
			u := w.begin(t)
			caller := w.caller
			if tc.foreign {
				caller.Service = "hiring"
			}
			w.external.denied = tc.denied
			_, err := w.upload.GetUpload(t.Context(), caller, u.Session.ID)
			if tc.foreign || tc.denied {
				requireApp(t, err, apperr.Forbidden)
			} else {
				requireError(t, err, nil)
			}
		})
	}
}

func TestGetUploadOperation(t *testing.T) {
	for _, tc := range []struct {
		name    string
		foreign bool
	}{{"own namespace", false}, {"foreign namespace", true}} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorkflow(t)
			u := w.begin(t)
			caller := w.caller
			if tc.foreign {
				caller.Service = "hiring"
			}
			observed, err := w.upload.GetUploadOperation(t.Context(), caller, u.Session.BeginOperationID)
			if tc.foreign {
				requireError(t, err, domain.ErrNotFound)
				return
			}
			requireError(t, err, nil)
			if observed.Session.ID != u.Session.ID {
				t.Fatal(observed.Session.ID)
			}
		})
	}
}

func TestGetFileStatus(t *testing.T) {
	for _, tc := range []struct {
		name    string
		foreign bool
	}{{"own binding", false}, {"another file binding", true}} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorkflow(t)
			u := w.begin(t)
			bindingID := u.Binding.ID
			if tc.foreign {
				bindingID = w.begin(t).Binding.ID
			}
			_, err := w.upload.GetFileStatus(t.Context(), w.caller, u.File.ID, bindingID)
			if tc.foreign {
				requireApp(t, err, apperr.Forbidden)
			} else {
				requireError(t, err, nil)
			}
		})
	}
}

func requireApp(t *testing.T, err error, want apperr.Kind) {
	t.Helper()
	var app *apperr.Error
	if !errors.As(err, &app) || app.Category() != string(want) {
		t.Fatalf("error = %v, want application category %s", err, want)
	}
}
