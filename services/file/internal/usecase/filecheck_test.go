package usecase_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
	"github.com/krackl1n/careeria/services/file/internal/domain/check"
	"github.com/krackl1n/careeria/services/file/internal/domain/file"
	"github.com/krackl1n/careeria/services/file/internal/usecase/apperr"
)

func TestCheckFile(t *testing.T) {
	for _, tc := range []struct {
		name            string
		scannerError    bool
		inspectionError bool
		invalidScanner  bool
		reject          bool
		oversize        bool
		release         bool
	}{
		{name: "all checks pass"}, {name: "scanner unavailable then retry", scannerError: true}, {name: "inspection unavailable", inspectionError: true}, {name: "invalid scanner result", invalidScanner: true}, {name: "threat found", reject: true}, {name: "purpose size exceeded", oversize: true}, {name: "release during scanning", release: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorkflow(t)
			u := w.complete(t)
			if tc.scannerError {
				w.external.scanErr = errors.New("scanner unavailable")
			}
			if tc.inspectionError {
				w.external.inspectErr = errors.New("cannot read pinned version")
			}
			if tc.invalidScanner {
				w.external.scanOutcome.Status = check.Running
			}
			if tc.reject {
				w.external.scanOutcome = check.Outcome{Status: check.Failed, Code: "THREAT_FOUND"}
			}
			if tc.oversize {
				w.external.metadata.SizeBytes = 2048
			}
			if tc.release {
				w.external.onScan = func() {
					current, err := w.upload.GetUpload(t.Context(), w.caller, u.Session.ID)
					requireError(t, err, nil)
					_, _, err = w.binding.ReleaseBinding(t.Context(), w.caller, u.File.ID, u.Binding.ID, uuid.New(), current.File.Version, current.Binding.Version)
					requireError(t, err, nil)
				}
			}
			f, err := w.check.CheckFile(t.Context(), u.Session.ID)
			if tc.release {
				requireApp(t, err, apperr.FailedPrecondition)
				current, err := w.d.files.GetByID(t.Context(), u.File.ID)
				requireError(t, err, nil)
				if current.State != file.Deleting {
					t.Fatal(current.State)
				}
				return
			}
			if tc.scannerError || tc.inspectionError || tc.invalidScanner {
				requireApp(t, err, apperr.Unavailable)
				if f.State != file.Checking {
					t.Fatal(f.State)
				}
				latest, err := w.d.checks.ListLatest(t.Context(), f.ID, f.StorageVersionID)
				requireError(t, err, nil)
				hasError := false
				for _, c := range latest {
					hasError = hasError || c.Status == check.Error
				}
				if !hasError {
					t.Fatal("technical error was not persisted")
				}
				if tc.scannerError {
					w.external.scanErr = nil
					f, err = w.check.CheckFile(t.Context(), u.Session.ID)
					requireError(t, err, nil)
					if f.State != file.Ready || w.external.scanned != 2 {
						t.Fatalf("retry state = %s, scans = %d", f.State, w.external.scanned)
					}
				}
				return
			}
			if tc.reject || tc.oversize {
				requireError(t, err, domain.ErrContentRejected)
				if f.State != file.Rejected || f.RejectionCode == "" {
					t.Fatalf("rejected = %#v", f)
				}
				_, err = w.check.CheckFile(t.Context(), u.Session.ID)
				requireError(t, err, domain.ErrContentRejected)
				return
			}
			requireError(t, err, nil)
			if f.State != file.Ready || f.Verified == nil {
				t.Fatalf("ready = %#v", f)
			}
			_, err = w.check.CheckFile(t.Context(), u.Session.ID)
			requireError(t, err, nil)
			if w.external.scanned != 1 {
				t.Fatal("ready replay reran the scanner")
			}
		})
	}
}
