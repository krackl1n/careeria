package usecase_test

import (
	"testing"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
	"github.com/krackl1n/careeria/services/file/internal/domain/binding"
	"github.com/krackl1n/careeria/services/file/internal/domain/file"
	"github.com/krackl1n/careeria/services/file/internal/usecase/apperr"
)

func TestBindFile(t *testing.T) {
	for _, tc := range []struct {
		name    string
		stale   bool
		changed bool
	}{
		{name: "independent binding and replay"},
		{name: "stale common guard", stale: true},
		{name: "operation attributes differ", changed: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorkflow(t)
			u := w.ready(t)
			op, target := uuid.New(), uuid.New()
			b, version, err := w.binding.BindFile(t.Context(), w.caller, u.File.ID, op, u.File.Version, "application", target)
			requireError(t, err, nil)
			if b.Status != binding.Active || version != u.File.Version+1 {
				t.Fatal(b, version)
			}
			resourceID := target
			if tc.changed {
				resourceID = uuid.New()
			}
			if tc.stale {
				_, _, err = w.binding.BindFile(t.Context(), w.caller, u.File.ID, uuid.New(), u.File.Version, "application", uuid.New())
				requireApp(t, err, apperr.Aborted)
				return
			}
			replay, replayVersion, err := w.binding.BindFile(t.Context(), w.caller, u.File.ID, op, 1, "application", resourceID)
			if tc.changed {
				requireError(t, err, domain.ErrOperationReused)
				return
			}
			requireError(t, err, nil)
			if replay.ID != b.ID || replayVersion != version {
				t.Fatal("bind replay created another binding")
			}
		})
	}
}

func TestReleaseBinding(t *testing.T) {
	for _, tc := range []struct {
		name    string
		pending bool
	}{{"independent binding retained", false}, {"open upload protected", true}} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorkflow(t)
			if tc.pending {
				u := w.begin(t)
				_, _, err := w.binding.ReleaseBinding(t.Context(), w.caller, u.File.ID, u.Binding.ID, uuid.New(), u.File.Version, u.Binding.Version)
				requireError(t, err, nil)
				f, err := w.d.files.GetByID(t.Context(), u.File.ID)
				requireError(t, err, nil)
				if f.State != file.Uploading {
					t.Fatal("protected upload was marked for deletion")
				}
				return
			}
			u := w.ready(t)
			op, target := uuid.New(), uuid.New()
			second, version, err := w.binding.BindFile(t.Context(), w.caller, u.File.ID, op, u.File.Version, "application", target)
			requireError(t, err, nil)
			releaseOp := uuid.New()
			firstReleased, version, err := w.binding.ReleaseBinding(t.Context(), w.caller, u.File.ID, u.Binding.ID, releaseOp, version, u.Binding.Version)
			requireError(t, err, nil)
			current, err := w.d.files.GetByID(t.Context(), u.File.ID)
			requireError(t, err, nil)
			if current.State != file.Ready {
				t.Fatal("releasing one binding deleted a retained file")
			}
			replay, replayedVersion, err := w.binding.ReleaseBinding(t.Context(), w.caller, u.File.ID, u.Binding.ID, releaseOp, 1, 1)
			requireError(t, err, nil)
			if replay.Version != firstReleased.Version || replayedVersion != version {
				t.Fatal("release replay advanced versions")
			}
			_, _, err = w.binding.ReleaseBinding(t.Context(), w.caller, u.File.ID, u.Binding.ID, uuid.New(), version, firstReleased.Version)
			requireError(t, err, domain.ErrOperationReused)
			released, finalVersion, err := w.binding.ReleaseBinding(t.Context(), w.caller, u.File.ID, second.ID, uuid.New(), version, second.Version)
			requireError(t, err, nil)
			current, err = w.d.files.GetByID(t.Context(), u.File.ID)
			requireError(t, err, nil)
			if current.State != file.Deleting {
				t.Fatal("last binding did not schedule deletion")
			}
			replay, _, err = w.binding.BindFile(t.Context(), w.caller, u.File.ID, op, 1, "application", target)
			requireError(t, err, nil)
			if replay.Status != binding.Released || replay.Version != released.Version {
				t.Fatal("released binding was resurrected")
			}
			_, _, err = w.binding.BindFile(t.Context(), w.caller, u.File.ID, uuid.New(), finalVersion, "application", uuid.New())
			requireApp(t, err, apperr.FailedPrecondition)
		})
	}
}

func TestGetDownloadURL(t *testing.T) {
	for _, tc := range []struct {
		name     string
		released bool
		denied   bool
	}{{name: "pinned version"}, {name: "released binding", released: true}, {name: "access denied", denied: true}} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorkflow(t)
			u := w.ready(t)
			if tc.released {
				_, _, err := w.binding.ReleaseBinding(t.Context(), w.caller, u.File.ID, u.Binding.ID, uuid.New(), u.File.Version, u.Binding.Version)
				requireError(t, err, nil)
			}
			w.external.denied = tc.denied
			_, err := w.binding.GetDownloadURL(t.Context(), w.caller, u.File.ID, u.Binding.ID)
			if tc.denied {
				requireApp(t, err, apperr.Forbidden)
				return
			}
			if tc.released {
				requireApp(t, err, apperr.FailedPrecondition)
				return
			}
			requireError(t, err, nil)
			if w.external.downloaded.Key != u.File.StorageObjectKey || w.external.downloaded.VersionID != u.File.StorageVersionID {
				t.Fatal("download did not pin the checked version")
			}
		})
	}
}

func TestResolveBindingRelease(t *testing.T) {
	for _, tc := range []struct {
		name    string
		ready   bool
		bound   bool
		changed bool
	}{{name: "unverified reservation cancelled"}, {name: "ready unbound reservation cancelled", ready: true}, {name: "lost binding reply", ready: true, bound: true}, {name: "changed release key rejected", ready: true, changed: true}} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorkflow(t)
			u := w.begin(t)
			if tc.ready {
				u = w.ready(t)
			}
			bindID, releaseID, target := uuid.New(), uuid.New(), uuid.New()
			if tc.bound {
				_, _, err := w.binding.BindFile(t.Context(), w.caller, u.File.ID, bindID, u.File.Version, "application", target)
				requireError(t, err, nil)
			}
			_, released, err := w.binding.ResolveBindingRelease(t.Context(), w.caller, u.File.ID, bindID, releaseID, "application", target)
			requireError(t, err, nil)
			if released.Status != binding.Released || released.BindOperationID != bindID || released.ReleaseOperationID != releaseID {
				t.Fatal("wrong cancellation receipt")
			}
			replayKey := releaseID
			if tc.changed {
				replayKey = uuid.New()
			}
			_, replay, err := w.binding.ResolveBindingRelease(t.Context(), w.caller, u.File.ID, bindID, replayKey, "application", target)
			if tc.changed {
				requireError(t, err, domain.ErrOperationReused)
				return
			}
			requireError(t, err, nil)
			if replay.ID != released.ID || replay.Version != released.Version {
				t.Fatal("replay changed cancellation")
			}
			late, _, err := w.binding.BindFile(t.Context(), w.caller, u.File.ID, bindID, 1, "application", target)
			requireError(t, err, nil)
			if late.Status != binding.Released {
				t.Fatal("late binding resurrected cancelled reservation")
			}
		})
	}
}
