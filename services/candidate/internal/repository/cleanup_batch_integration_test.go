package repository_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/app"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	cleanup "github.com/krackl1n/careeria/services/candidate/internal/domain/resumecleanup"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

func cleanupJobs(t *testing.T, count int) (*app.App, []*cleanup.Job, time.Time) {
	t.Helper()
	repos, err := app.New(&app.Dependencies{Postgres: database(t)})
	must(t, err)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)
	p, err := profile.New(uuid.New(), uuid.New(), profile.Presentation{DisplayName: "Batch"}, now)
	must(t, err)
	must(t, repos.Profiles().Create(ctx, p, uuid.New(), "profile"))
	r, err := resume.New(uuid.New(), p.ID, "CV", "en", now)
	must(t, err)
	must(t, repos.Resumes().Create(ctx, r, uuid.New(), "resume"))
	jobs := make([]*cleanup.Job, 0, count)
	for i := 0; i < count; i++ {
		v, err := resumeversion.New(uuid.New(), r.ID, uuid.New(), int32(i+1), "upload", "cv.pdf", now)
		must(t, err)
		must(t, repos.ResumeVersions().Create(ctx, v))
		job, err := cleanup.New(uuid.New(), v.ID, uuid.New(), v.OperationID, nil, "CANCELLED", now)
		must(t, err)
		must(t, repos.CleanupJobs().Create(ctx, job))
		jobs = append(jobs, job)
	}
	return repos, jobs, now
}

func TestCleanupUpdateBatch(t *testing.T) {
	for _, tc := range []struct {
		name  string
		stale bool
	}{
		{
			"all versions match",
			false,
		},
		{
			"one conflict rolls entire batch back",
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repos, jobs, now := cleanupJobs(t, 3)
			ctx := context.Background()
			expected := make([]int64, len(jobs))
			for i, j := range jobs {
				expected[i] = j.Version
				must(t, j.Claim(uuid.New(), now, time.Minute))
			}
			if tc.stale {
				changed, err := repos.CleanupJobs().Get(ctx, jobs[1].ID)
				must(t, err)
				must(t, changed.Schedule(nil, now))
				must(t, repos.CleanupJobs().Update(ctx, changed, 1))
			}
			err := repos.Transactions().Do(ctx, func(tx context.Context) error { return repos.CleanupJobs().UpdateBatch(tx, jobs, expected) })
			if tc.stale && !errors.Is(err, domain.ErrConflict) {
				t.Fatalf("error=%v, want conflict", err)
			}
			if !tc.stale {
				must(t, err)
			}
			for i, j := range jobs {
				saved, err := repos.CleanupJobs().Get(ctx, j.ID)
				must(t, err)
				wantVersion := int64(2)
				wantStatus := cleanup.Processing
				if tc.stale {
					wantStatus = cleanup.Pending
					if i != 1 {
						wantVersion = 1
					}
				}
				if saved.Version != wantVersion || saved.Status != wantStatus {
					t.Fatalf("job %d: version=%d status=%s", i, saved.Version, saved.Status)
				}
			}
		})
	}
}

func TestCleanupLockPending(t *testing.T) {
	for _, tc := range []struct {
		name  string
		jobs  int
		first int
	}{
		{
			"three jobs",
			3,
			2,
		},
		{
			"five jobs",
			5,
			3,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repos, _, now := cleanupJobs(t, tc.jobs)
			ctx := context.Background()
			seen := map[uuid.UUID]bool{}
			must(t, repos.Transactions().Do(ctx, func(tx context.Context) error {
				first, err := repos.CleanupJobs().LockPending(tx, tc.first, now)
				if err != nil {
					return err
				}
				if len(first) != tc.first {
					t.Fatalf("first worker got %d jobs", len(first))
				}
				for _, j := range first {
					seen[j.ID] = true
				}
				return repos.Transactions().Do(ctx, func(other context.Context) error {
					second, err := repos.CleanupJobs().LockPending(other, tc.first, now)
					if err != nil {
						return err
					}
					if len(second) != tc.jobs-tc.first {
						t.Fatalf("second worker got %d jobs", len(second))
					}
					if seen[second[0].ID] {
						t.Fatal("workers claimed the same job")
					}
					return nil
				})
			}))
		})
	}
}
