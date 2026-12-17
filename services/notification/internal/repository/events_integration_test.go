package repository_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain"
	"github.com/krackl1n/careeria/services/notification/internal/domain/content"
	"github.com/krackl1n/careeria/services/notification/internal/domain/job"
	jobrepo "github.com/krackl1n/careeria/services/notification/internal/repository/job"
)

type failingBatch struct{ *jobrepo.PostgresRepository }

func (r failingBatch) CreateMany(ctx context.Context, jobs []*job.Job) error {
	if err := r.PostgresRepository.CreateMany(ctx, jobs); err != nil {
		return err
	}
	return errors.New("injected batch failure")
}

func TestProcessEvent(t *testing.T) {
	for _, tt := range []struct {
		name     string
		replay   bool
		conflict bool
		rollback bool
		missing  bool
		want     error
	}{
		{name: "full fanout"}, {name: "redelivery", replay: true}, {name: "changed event", replay: true, conflict: true, want: domain.ErrAlreadyExists}, {name: "atomic rollback", rollback: true}, {name: "missing revision", missing: true, want: domain.ErrNotFound},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			id := uuid.New()
			recipients := []uuid.UUID{uuid.New(), uuid.New()}
			revisions := []uuid.UUID{ruRevision, enRevision}
			if tt.missing {
				revisions[1] = uuid.New()
			}
			service := f.service
			if tt.rollback {
				service = f.build(t, failingBatch{f.jobs}, f.inbox, nil)
			}
			err := service.ProcessEvent(t.Context(), "test", id, "hash", recipients, revisions, content.Parameters{"message": "hello"}, f.clock.Now())
			if tt.rollback {
				if err == nil {
					t.Fatal("missing injected failure")
				}
				if count(t, f, "delivery_jobs") != 0 || count(t, f, "processed_events") != 0 {
					t.Fatal("partial fanout committed")
				}
				return
			}
			if !tt.replay {
				if !errors.Is(err, tt.want) {
					t.Fatalf("unexpected result: %v", err)
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}
				hash := "hash"
				if tt.conflict {
					hash = "different"
				}
				err = service.ProcessEvent(t.Context(), "test", id, hash, recipients, revisions, content.Parameters{"message": "hello"}, f.clock.Now())
				if !errors.Is(err, tt.want) {
					t.Fatalf("replay: %v", err)
				}
			}
			expected := 4
			receipts := 1
			if tt.missing {
				expected = 0
				receipts = 0
			}
			if count(t, f, "delivery_jobs") != expected || count(t, f, "processed_events") != receipts {
				t.Fatal("wrong fanout count")
			}
		})
	}
}
