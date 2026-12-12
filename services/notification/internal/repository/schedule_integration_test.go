package repository_test

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain"
	"github.com/krackl1n/careeria/services/notification/internal/domain/content"
)

func TestSchedule(t *testing.T) {
	for _, tt := range []struct {
		name     string
		replay   bool
		conflict bool
		denied   bool
		want     error
	}{
		{name: "new"}, {name: "same attributes", replay: true}, {name: "key conflict", replay: true, conflict: true, want: domain.ErrAlreadyExists}, {name: "sender denied", denied: true, want: domain.ErrForbidden},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			ctx := t.Context()
			key := uuid.New()
			at := f.clock.Now().Add(time.Hour)
			params := content.Parameters{"message": "hello"}
			actor := f.actor
			if tt.denied {
				actor = uuid.New()
			}
			first, err := f.service.Schedule(ctx, actor, key, f.recipient, ruRevision, params, at)
			if tt.denied {
				if !errors.Is(err, tt.want) {
					t.Fatalf("want %v, got %v", tt.want, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if tt.replay {
				if tt.conflict {
					params["message"] = "different"
				}
				second, err := f.service.Schedule(ctx, actor, key, f.recipient, ruRevision, params, at)
				if !errors.Is(err, tt.want) {
					t.Fatalf("want %v, got %v", tt.want, err)
				}
				if err == nil && second.ID != first.ID {
					t.Fatal("replay created a new job")
				}
			}
			if count(t, f, "delivery_jobs") != 1 {
				t.Fatal("wrong job count")
			}
		})
	}
}

func TestScheduleConcurrent(t *testing.T) {
	for _, workers := range []int{2, 8} {
		t.Run(string(rune('0'+workers)), func(t *testing.T) {
			f := newFixture(t)
			key := uuid.New()
			ids := make(chan uuid.UUID, workers)
			errs := make(chan error, workers)
			var wg sync.WaitGroup
			at := f.clock.Now()
			for range workers {
				wg.Go(func() {
					j, err := f.service.Schedule(t.Context(), f.actor, key, f.recipient, ruRevision, content.Parameters{"message": "same"}, at)
					if err != nil {
						errs <- err
						return
					}
					ids <- j.ID
				})
			}
			wg.Wait()
			close(errs)
			close(ids)
			for err := range errs {
				t.Error(err)
			}
			var first uuid.UUID
			for id := range ids {
				if first == uuid.Nil {
					first = id
				}
				if id != first {
					t.Fatal("concurrent schedule returned different jobs")
				}
			}
			if count(t, f, "delivery_jobs") != 1 {
				t.Fatal("duplicate creation")
			}
		})
	}
}
