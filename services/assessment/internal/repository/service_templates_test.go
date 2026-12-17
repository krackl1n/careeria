package repository_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/task"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
)

func TestCreateTemplateService(t *testing.T) {
	for _, tc := range []struct {
		name            string
		changed, denied bool
	}{
		{name: "idempotent create"},
		{name: "different configuration", changed: true},
		{name: "rights rechecked on replay", denied: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newServices(t)
			ext := f.external
			key := uuid.New()
			config := revision.Configuration{}
			parent, first, err := f.templates.CreateTemplate(t.Context(), ext.recruiter, ext.company, key, "Draft", config)
			requireError(t, err, nil)
			if tc.changed {
				config.HasPassingThreshold = true
			}
			f.external.denied = tc.denied
			duplicate, initial, err := f.templates.CreateTemplate(t.Context(), ext.recruiter, ext.company, key, "Draft", config)
			if tc.changed {
				requireApplicationError(t, err, apperr.AlreadyExists, "assessment_request_reused")
				return
			}
			if tc.denied {
				requireApplicationError(t, err, apperr.NotFound, "")
				return
			}
			requireError(t, err, nil)
			if duplicate.ID != parent.ID || initial.ID != first.ID {
				t.Fatal("creation replay changed IDs")
			}
			var events int
			err = f.d.client.Executor(t.Context()).QueryRow(t.Context(), "SELECT count(*) FROM public.outbox_messages").Scan(&events)
			requireError(t, err, nil)
			if events != 2 {
				t.Fatalf("events=%d", events)
			}
		})
	}
}

func TestCreateRevisionService(t *testing.T) {
	for _, tc := range []struct {
		name       string
		concurrent bool
	}{
		{name: "replay ignores stale expected version"},
		{name: "concurrent same operation", concurrent: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newServices(t)
			ext := f.external
			parent, _, err := f.templates.CreateTemplate(t.Context(), ext.recruiter, ext.company, uuid.New(), "Draft", revision.Configuration{})
			requireError(t, err, nil)
			key := uuid.New()
			ids := make(chan uuid.UUID, 2)
			failures := make(chan error, 2)
			var wg sync.WaitGroup
			create := func() {
				defer wg.Done()
				created, _, err := f.templates.CreateRevision(t.Context(), ext.recruiter, parent.ID, key, parent.Version, revision.Configuration{})
				failures <- err
				if err == nil {
					ids <- created.ID
				}
			}
			if tc.concurrent {
				wg.Add(2)
				go create()
				go create()
			} else {
				wg.Add(1)
				create()
				wg.Add(1)
				create()
			}
			wg.Wait()
			close(failures)
			for err := range failures {
				requireError(t, err, nil)
			}
			if <-ids != <-ids {
				t.Fatal("duplicate revision created")
			}
			got, err := f.d.templates.GetByID(t.Context(), parent.ID)
			requireError(t, err, nil)
			if got.LastRevisionOrdinal != 2 || got.Version != 2 {
				t.Fatalf("counter=%+v", got)
			}
		})
	}
}

type failedEventEncoder struct{}

func (failedEventEncoder) Encode(any) ([]byte, error) { return nil, errors.New("encoding failed") }

func TestCreateTemplateEventRollback(t *testing.T) {
	for _, name := range []string{"encoding failure rolls back aggregate and receipt"} {
		t.Run(name, func(t *testing.T) {
			f := newServices(t)
			f.encoder = failedEventEncoder{}
			f.build(t)
			ext := f.external
			_, _, err := f.templates.CreateTemplate(t.Context(), ext.recruiter, ext.company, uuid.New(), "Draft", revision.Configuration{})
			requireApplicationError(t, err, apperr.Internal, "")
			var count int
			err = f.d.client.Executor(t.Context()).QueryRow(t.Context(), "SELECT count(*) FROM public.assessment_templates").Scan(&count)
			requireError(t, err, nil)
			if count != 0 {
				t.Fatal("partial aggregate committed")
			}
		})
	}
}

func TestPublishRevisionService(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		fileMissing, changed bool
	}{
		{name: "file unavailable", fileMissing: true},
		{name: "draft changed during file verification", changed: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newServices(t)
			source := f.published(t, false)
			next, _, err := f.templates.CreateRevision(t.Context(), f.external.recruiter, source.TemplateID, uuid.New(), 1, source.Configuration)
			requireError(t, err, nil)
			item := source.Tasks[0]
			replacement, err := task.New(uuid.New(), next.ID, item.Title(), item.Instructions(), item.TestSuiteFileID(), item.MaximumScore(), item.Position(), item.Languages())
			requireError(t, err, nil)
			next, err = f.templates.UpdateRevision(t.Context(), f.external.recruiter, next.TemplateID, next.ID, next.Version, next.Configuration, []task.Task{replacement})
			requireError(t, err, nil)
			f.external.missingFile = tc.fileMissing
			if tc.changed {
				f.external.onFiles = func() {
					requireError(t, f.d.tx.Do(t.Context(), func(ctx context.Context) error {
						current, err := f.d.revisions.Lock(ctx, next.TemplateID, next.ID)
						if err != nil {
							return err
						}
						before := current.Version
						if err := current.ReplaceDraft(current.Configuration, current.Tasks, f.clock.value); err != nil {
							return err
						}
						return f.d.revisions.Update(ctx, current, before)
					}), nil)
				}
			}
			_, err = f.templates.PublishRevision(t.Context(), f.external.recruiter, next.TemplateID, next.ID, next.Version)
			if tc.fileMissing {
				requireApplicationError(t, err, apperr.FailedPrecondition, "")
			} else {
				requireApplicationError(t, err, apperr.Aborted, "")
			}
			stored, err := f.d.revisions.GetByID(t.Context(), next.ID)
			requireError(t, err, nil)
			if stored.Status != revision.Draft {
				t.Fatal("unverified revision published")
			}
		})
	}
}
