package worker

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"
)

type blockingCleanup struct{ entered chan struct{} }

func (c blockingCleanup) RunBatch(ctx context.Context) error {
	close(c.entered)
	<-ctx.Done()
	return ctx.Err()
}
func TestShutdown(t *testing.T) {
	for _, name := range []string{"cancel active cleanup"} {
		t.Run(name, func(t *testing.T) {
			service := blockingCleanup{entered: make(chan struct{})}
			runner, err := New(service, Config{PollInterval: time.Minute, OperationTimeout: time.Minute}, slog.New(slog.NewTextHandler(io.Discard, nil)))
			if err != nil {
				t.Fatal(err)
			}
			done := make(chan error, 1)
			go func() { done <- runner.Start(t.Context()) }()
			select {
			case <-service.entered:
			case <-time.After(time.Second):
				t.Fatal("worker did not start")
			}
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			if err := runner.Shutdown(ctx); err != nil {
				t.Fatal(err)
			}
			if err := <-done; err != nil {
				t.Fatal(err)
			}
		})
	}
}
