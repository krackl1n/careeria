package runtime

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"
)

func TestPeriodicRetriesAndCancelsInFlight(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	retry := make(chan struct{})
	stopped := make(chan error, 1)
	attempts := 0
	worker := NewPeriodic(ctx, "test", time.Millisecond, slog.Default(), func(batch context.Context) error {
		attempts++
		if attempts == 1 {
			return errors.New("temporary")
		}
		close(retry)
		<-batch.Done()
		return batch.Err()
	})
	go func() { stopped <- worker.Start() }()
	select {
	case <-retry:
	case <-ctx.Done():
		t.Fatal("no retry")
	}
	if err := worker.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	if err := <-stopped; err != nil {
		t.Fatal(err)
	}
	if attempts != 2 {
		t.Fatalf("got %d calls", attempts)
	}
}
