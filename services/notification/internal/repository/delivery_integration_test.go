package repository_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain"
	"github.com/krackl1n/careeria/services/notification/internal/domain/content"
	"github.com/krackl1n/careeria/services/notification/internal/domain/inapp"
	"github.com/krackl1n/careeria/services/notification/internal/domain/job"
	"github.com/krackl1n/careeria/services/notification/internal/domain/revision"
	inapprepo "github.com/krackl1n/careeria/services/notification/internal/repository/inapp"
)

func schedule(t *testing.T, f *fixture) *job.Job {
	t.Helper()
	j, err := f.service.Schedule(t.Context(), f.actor, uuid.New(), f.recipient, ruRevision, content.Parameters{"message": "hello"}, f.clock.Now())
	if err != nil {
		t.Fatal(err)
	}
	return j
}

func claim(t *testing.T, f *fixture) *job.Job {
	t.Helper()
	jobs, err := f.service.FetchPending(t.Context(), 1)
	if err != nil || len(jobs) != 1 {
		t.Fatalf("claim: %v, jobs %d", err, len(jobs))
	}
	return jobs[0]
}

type failingInbox struct{ *inapprepo.PostgresRepository }

func (r failingInbox) Create(ctx context.Context, n *inapp.Notification) error {
	if err := r.PostgresRepository.Create(ctx, n); err != nil {
		return err
	}
	return errors.New("injected failure after inbox insert")
}

type rejectingRenderer struct{}

func (rejectingRenderer) Render(context.Context, *revision.Revision, content.Parameters) (content.Message, error) {
	return content.Message{}, errors.New("renderer must not run")
}

func TestExecute(t *testing.T) {
	for _, tt := range []struct {
		name            string
		invalidTemplate bool
		repeat          bool
		rollback        bool
	}{
		{name: "atomic success"}, {name: "render failure", invalidTemplate: true}, {name: "same lease twice", repeat: true}, {name: "rollback and frozen render", rollback: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			j := schedule(t, f)
			if tt.invalidTemplate {
				_, err := f.client.Executor(t.Context()).Exec(t.Context(), "UPDATE public.delivery_jobs SET template_payload='{}' WHERE id=$1", j.ID)
				if err != nil {
					t.Fatal(err)
				}
			}
			claimed := claim(t, f)
			service := f.service
			if tt.rollback {
				service = f.build(t, f.jobs, failingInbox{f.inbox}, nil)
			}
			err := service.Execute(t.Context(), claimed.ID, claimed.LeaseToken)
			if tt.rollback {
				if err == nil {
					t.Fatal("expected injected failure")
				}
				if count(t, f, "in_app_notifications") != 0 {
					t.Fatal("inbox insert escaped transaction")
				}
				stored, err := f.jobs.GetByID(t.Context(), j.ID)
				if err != nil {
					t.Fatal(err)
				}
				if stored.Status != job.Processing || stored.Rendered == nil || stored.Rendered.Body != "hello" {
					t.Fatal("attempt or rendering was not frozen")
				}
				f.clock.Advance(31 * time.Second)
				if err := f.service.RecoverLeases(t.Context(), 100); err != nil {
					t.Fatal(err)
				}
				f.clock.Advance(time.Minute)
				claimed = claim(t, f)
				service = f.build(t, f.jobs, f.inbox, rejectingRenderer{})
				if err := service.Execute(t.Context(), claimed.ID, claimed.LeaseToken); err != nil {
					t.Fatal(err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			stored, err := f.jobs.GetByID(t.Context(), j.ID)
			if err != nil {
				t.Fatal(err)
			}
			want := job.Succeeded
			inboxCount := 1
			if tt.invalidTemplate {
				want = job.Failed
				inboxCount = 0
			}
			if stored.Status != want || count(t, f, "in_app_notifications") != inboxCount {
				t.Fatalf("unexpected result %s", stored.Status)
			}
			if tt.repeat {
				if err := service.Execute(t.Context(), claimed.ID, claimed.LeaseToken); !errors.Is(err, domain.ErrLeaseLost) {
					t.Fatalf("duplicate execute: %v", err)
				}
				if count(t, f, "delivery_attempts") != 1 {
					t.Fatal("duplicate attempt")
				}
			}
		})
	}
}

func TestFetchPending(t *testing.T) {
	for _, workers := range []int{2, 4} {
		t.Run(string(rune('0'+workers)), func(t *testing.T) {
			f := newFixture(t)
			for range 8 {
				schedule(t, f)
			}
			var wg sync.WaitGroup
			results := make(chan []*job.Job, workers)
			errs := make(chan error, workers)
			for range workers {
				wg.Go(func() {
					jobs, err := f.service.FetchPending(t.Context(), 8)
					if err != nil {
						errs <- err
					}
					results <- jobs
				})
			}
			wg.Wait()
			close(results)
			close(errs)
			for err := range errs {
				t.Error(err)
			}
			seen := map[uuid.UUID]bool{}
			for jobs := range results {
				for _, j := range jobs {
					if seen[j.ID] {
						t.Fatal("double claim")
					}
					seen[j.ID] = true
				}
			}
			if len(seen) != 8 {
				t.Fatalf("claimed %d", len(seen))
			}
		})
	}
}

func TestExecuteConcurrentSameLease(t *testing.T) {
	for _, workers := range []int{2, 4} {
		t.Run(string(rune('0'+workers)), func(t *testing.T) {
			f := newFixture(t)
			schedule(t, f)
			j := claim(t, f)
			var wg sync.WaitGroup
			results := make(chan error, workers)
			for range workers {
				wg.Go(func() { results <- f.service.Execute(t.Context(), j.ID, j.LeaseToken) })
			}
			wg.Wait()
			close(results)
			success := 0
			for err := range results {
				if err == nil {
					success++
				}
			}
			if success != 1 || count(t, f, "delivery_attempts") != 1 || count(t, f, "in_app_notifications") != 1 {
				t.Fatalf("execute was not exclusive: %d successes", success)
			}
		})
	}
}

func TestRecoverLeases(t *testing.T) {
	for _, tt := range []struct {
		name      string
		exhausted bool
	}{{"retry", false}, {"limit", true}} {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			schedule(t, f)
			old := claim(t, f)
			if err := f.build(t, f.jobs, failingInbox{f.inbox}, nil).Execute(t.Context(), old.ID, old.LeaseToken); err == nil {
				t.Fatal("expected failure")
			}
			if tt.exhausted {
				_, err := f.client.Executor(t.Context()).Exec(t.Context(), "UPDATE public.delivery_jobs SET attempt_count=3 WHERE id=$1", old.ID)
				if err != nil {
					t.Fatal(err)
				}
			}
			f.clock.Advance(31 * time.Second)
			if err := f.service.RecoverLeases(t.Context(), 10); err != nil {
				t.Fatal(err)
			}
			stored, err := f.jobs.GetByID(t.Context(), old.ID)
			if err != nil {
				t.Fatal(err)
			}
			want := job.Retry
			if tt.exhausted {
				want = job.Failed
			}
			if stored.Status != want {
				t.Fatalf("got %s", stored.Status)
			}
			if err := f.service.Execute(t.Context(), old.ID, old.LeaseToken); !errors.Is(err, domain.ErrLeaseLost) {
				t.Fatalf("stale worker: %v", err)
			}
			var status string
			if err := f.client.Executor(t.Context()).QueryRow(t.Context(), "SELECT status FROM public.delivery_attempts WHERE job_id=$1", old.ID).Scan(&status); err != nil || status != "UNKNOWN" {
				t.Fatalf("attempt recovery: %s %v", status, err)
			}
		})
	}
}
