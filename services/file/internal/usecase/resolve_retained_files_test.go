package usecase_test

import (
	"testing"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain"
)

func TestResolveRetainedFiles(t *testing.T) {
	for _, tc := range []struct {
		name          string
		missing       bool
		wrongResource bool
		otherService  bool
		notReady      bool
		want          error
	}{
		{name: "active binding"},
		{name: "incomplete set", missing: true, want: domain.ErrNotFound},
		{name: "different resource", wrongResource: true, want: domain.ErrNotFound},
		{name: "different service", otherService: true, want: domain.ErrNotFound},
		{name: "not checked", notReady: true, want: domain.ErrNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorkflow(t)
			upload := w.complete(t)
			if !tc.notReady {
				_, err := w.check.CheckFile(t.Context(), upload.Session.ID)
				requireError(t, err, nil)
			}
			resourceID := upload.Binding.ResourceID
			caller := w.caller
			ids := []uuid.UUID{upload.File.ID}
			if tc.missing {
				ids = append(ids, uuid.New())
			}
			if tc.wrongResource {
				resourceID = uuid.New()
			}
			if tc.otherService {
				caller.Service = "another"
			}
			files, err := w.binding.ResolveRetainedFiles(t.Context(), caller, upload.Binding.ResourceType, resourceID, upload.File.Purpose, ids)
			requireError(t, err, tc.want)
			if tc.want != nil {
				if len(files) != 0 {
					t.Fatal("partial retention result")
				}
				return
			}
			if len(files) != 1 || files[0].BindingID != upload.Binding.ID || files[0].FileID != upload.File.ID || files[0].SHA256 == "" {
				t.Fatalf("unexpected retained files: %+v", files)
			}
		})
	}
}
