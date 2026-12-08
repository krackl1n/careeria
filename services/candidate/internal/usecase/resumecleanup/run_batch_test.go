package resumecleanup

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	cleanup "github.com/krackl1n/careeria/services/candidate/internal/domain/resumecleanup"
	file "github.com/krackl1n/careeria/services/candidate/internal/domain/resumefile"
)

type transactionKey struct{}
type directTransactions struct{ calls int }

func (t *directTransactions) Do(ctx context.Context, fn func(context.Context) error) error {
	t.calls++
	return fn(context.WithValue(ctx, transactionKey{}, true))
}

type batchClock struct{ now time.Time }

func (c *batchClock) Now() time.Time { return c.now }

type randomIDs struct{}

func (randomIDs) New() uuid.UUID { return uuid.New() }

type retrySchedule struct{}

func (retrySchedule) Next(_ int, now time.Time) time.Time { return now.Add(time.Second) }

type batchRepository struct {
	jobs                 []*cleanup.Job
	locks, reads, writes int
}

func (r *batchRepository) LockPending(context.Context, int, time.Time) ([]*cleanup.Job, error) {
	r.locks++
	return cloneJobs(r.jobs), nil
}

func (r *batchRepository) GetMany(context.Context, []uuid.UUID) ([]*cleanup.Job, error) {
	r.reads++
	return cloneJobs(r.jobs), nil
}

func (r *batchRepository) UpdateBatch(_ context.Context, jobs []*cleanup.Job, expected []int64) error {
	r.writes++
	for i, j := range jobs {
		for n, stored := range r.jobs {
			if stored.ID == j.ID {
				if stored.Version != expected[i] {
					return domain.ErrConflict
				}
				copy := *j
				r.jobs[n] = &copy
			}
		}
	}
	return nil
}

func cloneJobs(jobs []*cleanup.Job) []*cleanup.Job {
	out := make([]*cleanup.Job, len(jobs))
	for i, j := range jobs {
		copy := *j
		out[i] = &copy
	}
	return out
}

type batchBindings struct {
	values []cleanup.Binding
	calls  int
}

func (r *batchBindings) GetMany(context.Context, []uuid.UUID) ([]cleanup.Binding, error) {
	r.calls++
	return r.values, nil
}

type batchFiles struct {
	t            *testing.T
	observations map[uuid.UUID]file.Observation
	fail         bool
	releases     int
	clock        *batchClock
	expireLease  bool
}

func (f *batchFiles) Lookup(ctx context.Context, id uuid.UUID) (file.Observation, error) {
	f.t.Helper()
	if ctx.Value(transactionKey{}) != nil {
		f.t.Fatal("external lookup ran in database transaction")
	}
	if f.fail {
		return file.Observation{}, domain.ErrDependency
	}
	return f.observations[id], nil
}

func (f *batchFiles) Release(ctx context.Context, _ uuid.UUID, _ uuid.UUID, _ uuid.UUID, _ uuid.UUID, _ uuid.UUID) error {
	f.t.Helper()
	if ctx.Value(transactionKey{}) != nil {
		f.t.Fatal("external release ran in database transaction")
	}
	f.releases++
	if f.expireLease {
		f.clock.now = f.clock.now.Add(2 * time.Minute)
	}
	return nil
}

func TestRunBatch(t *testing.T) {
	for _, tc := range []struct {
		name              string
		count             int
		fail, expireLease bool
		want              cleanup.Status
		wantErr           error
	}{
		{
			name:  "one",
			count: 1,
			want:  cleanup.Done,
		},
		{
			name:  "twenty",
			count: 20,
			want:  cleanup.Done,
		},
		{
			name:  "hundred",
			count: 100,
			want:  cleanup.Done,
		},
		{
			name:    "retry file failure",
			count:   20,
			fail:    true,
			want:    cleanup.Pending,
			wantErr: domain.ErrDependency,
		},
		{
			name:        "expired lease is fenced",
			count:       1,
			expireLease: true,
			want:        cleanup.Processing,
			wantErr:     domain.ErrConflict,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clock := &batchClock{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
			repo := &batchRepository{}
			bindings := &batchBindings{}
			files := &batchFiles{
				t:            t,
				clock:        clock,
				observations: map[uuid.UUID]file.Observation{},
				fail:         tc.fail,
				expireLease:  tc.expireLease,
			}
			for i := 0; i < tc.count; i++ {
				binding := cleanup.Binding{
					ResumeVersionID:   uuid.New(),
					UploadOperationID: uuid.New(),
					CandidateID:       uuid.New(),
					IdentityID:        uuid.New(),
				}
				job, err := cleanup.New(uuid.New(), binding.ResumeVersionID, uuid.New(), binding.UploadOperationID, nil, "CANCELLED", clock.now)
				if err != nil {
					t.Fatal(err)
				}
				repo.jobs = append(repo.jobs, job)
				bindings.values = append(bindings.values, binding)
				files.observations[binding.UploadOperationID] = file.Observation{
					Resolved:        true,
					Exists:          true,
					OperationID:     binding.UploadOperationID,
					CandidateID:     binding.CandidateID,
					IdentityID:      binding.IdentityID,
					ResumeVersionID: binding.ResumeVersionID,
					Purpose:         file.Purpose,
					FileID:          uuid.New(),
				}
			}
			transactions := &directTransactions{}
			s, err := NewService(Dependencies{
				Transactions: transactions,
				IDs:          randomIDs{},
				Jobs:         repo,
				Bindings:     bindings,
				Files:        files,
				Clock:        clock,
				Retry:        retrySchedule{},
			}, Options{
				BatchSize: tc.count,
				Lease:     time.Minute,
			})
			if err != nil {
				t.Fatal(err)
			}
			err = s.RunBatch(context.Background())
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("error = %v, want %v", err, tc.wantErr)
			}
			if repo.locks != 1 || repo.reads != 1 || repo.writes != 2 || bindings.calls != 1 || transactions.calls != 2 {
				t.Fatalf("database calls depend on batch length: lock=%d read=%d writes=%d bindings=%d transactions=%d", repo.locks, repo.reads, repo.writes, bindings.calls, transactions.calls)
			}
			for _, j := range repo.jobs {
				if j.Status != tc.want {
					t.Fatalf("status=%s, want %s", j.Status, tc.want)
				}
				if tc.fail && (j.NextAttemptAt == nil || !j.NextAttemptAt.After(clock.now)) {
					t.Fatal("failed file was not scheduled for retry")
				}
			}
		})
	}
}
