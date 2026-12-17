package worker

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/file/internal/domain/file"
)

type Config struct {
	Concurrency      int
	CheckBatch       int
	PollInterval     time.Duration
	CheckRetryDelay  time.Duration
	OperationTimeout time.Duration
}

func (c Config) Validate() error {
	if c.Concurrency < 1 || c.CheckBatch < 1 || c.PollInterval <= 0 || c.CheckRetryDelay <= 0 || c.OperationTimeout <= 0 {
		return fmt.Errorf("file worker limits and intervals must be positive")
	}
	return nil
}

type Checker interface {
	FetchPending(context.Context, time.Time, int) ([]uuid.UUID, error)
	CheckFile(context.Context, uuid.UUID) (*file.File, error)
}

type Cleanup interface {
	RecoverExpired(context.Context) (int, error)
	ExpireUploads(context.Context) (int, error)
	ReconcileUploads(context.Context) (int, error)
	RunBatch(context.Context) (int, error)
}

type Pool struct {
	checker Checker
	cleanup Cleanup
	cfg     Config
	logger  *slog.Logger
	mu      sync.Mutex
	cancel  context.CancelFunc
	done    chan struct{}
}

func New(checker Checker, cleanup Cleanup, cfg Config, logger *slog.Logger) (*Pool, error) {
	if checker == nil || cleanup == nil || logger == nil {
		return nil, fmt.Errorf("file worker checker, cleanup and logger are required")
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &Pool{checker: checker, cleanup: cleanup, cfg: cfg, logger: logger, done: make(chan struct{})}, nil
}

func (*Pool) Name() string { return "file-worker" }
func (p *Pool) Start(parent context.Context) error {
	if parent == nil {
		return fmt.Errorf("file worker context is required")
	}
	ctx, cancel := context.WithCancel(parent)
	p.mu.Lock()
	if p.cancel != nil {
		p.mu.Unlock()
		cancel()
		return fmt.Errorf("file worker already started")
	}
	p.cancel = cancel
	p.mu.Unlock()
	defer cancel()
	defer close(p.done)
	ticker := time.NewTicker(p.cfg.PollInterval)
	defer ticker.Stop()
	for {
		if ctx.Err() != nil {
			return nil
		}
		for _, operation := range []struct {
			name string
			run  func(context.Context) (int, error)
		}{
			{"recover cleanup leases", p.cleanup.RecoverExpired},
			{"expire uploads", p.cleanup.ExpireUploads},
			{"reconcile uploads", p.cleanup.ReconcileUploads},
			{"cleanup files", p.cleanup.RunBatch},
		} {
			step, stop := context.WithTimeout(ctx, p.cfg.OperationTimeout)
			_, err := operation.run(step)
			stop()
			if err != nil && ctx.Err() == nil {
				p.logger.ErrorContext(ctx, operation.name, "error", err)
			}
		}
		step, stop := context.WithTimeout(ctx, p.cfg.OperationTimeout)
		ids, err := p.checker.FetchPending(step, time.Now().UTC().Add(-p.cfg.CheckRetryDelay), p.cfg.CheckBatch)
		stop()
		if err != nil && ctx.Err() == nil {
			p.logger.ErrorContext(ctx, "find pending file checks", "error", err)
		}
		var group sync.WaitGroup
		queue := make(chan uuid.UUID, len(ids))
		for _, id := range ids {
			queue <- id
		}
		close(queue)
		for range p.cfg.Concurrency {
			group.Go(func() {
				for id := range queue {
					if ctx.Err() != nil {
						return
					}
					inspection, done := context.WithTimeout(ctx, p.cfg.OperationTimeout)
					_, err := p.checker.CheckFile(inspection, id)
					done()
					if err != nil && ctx.Err() == nil {
						p.logger.ErrorContext(ctx, "check file", "session_id", id, "error", err)
					}
				}
			})
		}
		group.Wait()
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

func (p *Pool) Shutdown(ctx context.Context) error {
	p.mu.Lock()
	cancel := p.cancel
	p.mu.Unlock()
	if cancel == nil {
		return nil
	}
	cancel()
	select {
	case <-p.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
