package worker

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

type Cleanup interface{ RunBatch(context.Context) error }
type Config struct {
	PollInterval     time.Duration
	OperationTimeout time.Duration
}

func (c Config) Validate() error {
	if c.PollInterval <= 0 || c.OperationTimeout <= 0 {
		return fmt.Errorf("candidate worker interval and timeout must be positive")
	}
	return nil
}

type Runner struct {
	cleanup Cleanup
	cfg     Config
	logger  *slog.Logger
	mu      sync.Mutex
	cancel  context.CancelFunc
	done    chan struct{}
}

func New(cleanup Cleanup, cfg Config, logger *slog.Logger) (*Runner, error) {
	if cleanup == nil || logger == nil {
		return nil, fmt.Errorf("candidate cleanup worker service and logger are required")
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &Runner{cleanup: cleanup, cfg: cfg, logger: logger, done: make(chan struct{})}, nil
}
func (*Runner) Name() string { return "candidate-resume-cleanup" }
func (r *Runner) Start(parent context.Context) error {
	if parent == nil {
		return fmt.Errorf("candidate worker context is required")
	}
	ctx, cancel := context.WithCancel(parent)
	r.mu.Lock()
	if r.cancel != nil {
		r.mu.Unlock()
		cancel()
		return fmt.Errorf("candidate cleanup worker already started")
	}
	r.cancel = cancel
	r.mu.Unlock()
	defer cancel()
	defer close(r.done)
	ticker := time.NewTicker(r.cfg.PollInterval)
	defer ticker.Stop()
	for {
		if ctx.Err() != nil {
			return nil
		}
		operation, stop := context.WithTimeout(ctx, r.cfg.OperationTimeout)
		err := r.cleanup.RunBatch(operation)
		stop()
		if err != nil && ctx.Err() == nil {
			r.logger.ErrorContext(ctx, "candidate resume cleanup failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}
func (r *Runner) Shutdown(ctx context.Context) error {
	r.mu.Lock()
	cancel := r.cancel
	r.mu.Unlock()
	if cancel == nil {
		return nil
	}
	cancel()
	select {
	case <-r.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
