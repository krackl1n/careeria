package worker

import (
	"context"
	"io"
	"log/slog"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/file/internal/domain/file"
)

type taskStub struct {
	checked chan bool
	steps   atomic.Int32
}

func (s *taskStub) FetchPending(context.Context, time.Time, int) ([]uuid.UUID, error) {
	return []uuid.UUID{uuid.New()}, nil
}

func (s *taskStub) CheckFile(ctx context.Context, _ uuid.UUID) (*file.File, error) {
	_, deadline := ctx.Deadline()
	s.checked <- deadline
	return nil, nil
}

func (s *taskStub) RecoverExpired(context.Context) (int, error)   { s.steps.Add(1); return 0, nil }
func (s *taskStub) ExpireUploads(context.Context) (int, error)    { s.steps.Add(1); return 0, nil }
func (s *taskStub) ReconcileUploads(context.Context) (int, error) { s.steps.Add(1); return 0, nil }
func (s *taskStub) RunBatch(context.Context) (int, error)         { s.steps.Add(1); return 0, nil }

func TestStartAndShutdown(t *testing.T) {
	for _, concurrency := range []int{1, 2} {
		t.Run(strconv.Itoa(concurrency), func(t *testing.T) {
			s := &taskStub{checked: make(chan bool, 1)}
			p, err := New(
				s,
				s,
				Config{Concurrency: concurrency, CheckBatch: 10, PollInterval: time.Hour, CheckRetryDelay: time.Second, OperationTimeout: time.Second},
				slog.New(slog.NewTextHandler(io.Discard, nil)),
			)
			if err != nil {
				t.Fatal(err)
			}
			parent, cancel := context.WithCancel(t.Context())
			defer cancel()
			done := make(chan error, 1)
			go func() { done <- p.Start(parent) }()
			select {
			case deadline := <-s.checked:
				if !deadline {
					t.Fatal("worker did not bound the inspection")
				}
			case <-time.After(time.Second):
				t.Fatal("worker did not run")
			}
			ctx, stop := context.WithTimeout(t.Context(), time.Second)
			defer stop()
			if err := p.Shutdown(ctx); err != nil {
				t.Fatal(err)
			}
			if err := <-done; err != nil {
				t.Fatal(err)
			}
			if s.steps.Load() != 4 {
				t.Fatalf("cleanup phases = %d", s.steps.Load())
			}
		})
	}
}
