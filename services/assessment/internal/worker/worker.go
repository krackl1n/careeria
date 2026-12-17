package worker

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

type Config struct {
	BatchSize        int
	PollInterval     time.Duration
	OperationTimeout time.Duration
}

func (c Config) Validate() error {
	if c.BatchSize < 1 || c.BatchSize > 100 || c.PollInterval <= 0 || c.OperationTimeout <= 0 {
		return fmt.Errorf("batch size must be 1..100 and poll interval and timeout must be positive")
	}
	return nil
}

type Batch func(context.Context, int) (int, error)

type Worker struct {
	name   string
	config Config
	logger *slog.Logger
	batch  Batch
	ctx    context.Context
	stop   context.CancelFunc
	done   chan struct{}
}

func New(parent context.Context, name string, cfg Config, logger *slog.Logger, batch Batch) *Worker {
	ctx, stop := context.WithCancel(parent)
	return &Worker{name: name, config: cfg, logger: logger, batch: batch, ctx: ctx, stop: stop, done: make(chan struct{})}
}

func (w *Worker) Name() string { return w.name }

func (w *Worker) Start() error {
	defer close(w.done)
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		select {
		case <-w.ctx.Done():
			return nil
		case <-timer.C:
			ctx, cancel := context.WithTimeout(w.ctx, w.config.OperationTimeout)
			count, err := w.batch(ctx, w.config.BatchSize)
			cancel()
			if err != nil && w.ctx.Err() == nil {
				w.logger.Error("assessment batch failed", "worker", w.name, "error", err)
			} else if count > 0 {
				w.logger.Info("assessment batch processed", "worker", w.name, "count", count)
			}
			timer.Reset(w.config.PollInterval)
		}
	}
}

func (w *Worker) Shutdown(ctx context.Context) error {
	w.stop()
	select {
	case <-w.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
