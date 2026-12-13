package worker

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/communication/internal/domain/sendoperation"
	"log/slog"
	"sync"
	"time"
)

type Config struct {
	Concurrency      int
	PollInterval     time.Duration
	OperationTimeout time.Duration
}

func (c Config) Validate() error {
	if c.Concurrency < 1 || c.Concurrency > 100 || c.PollInterval <= 0 || c.OperationTimeout <= 0 {
		return fmt.Errorf("valid communication worker concurrency, interval and timeout are required")
	}
	return nil
}

type Recovery interface {
	Claim(context.Context) ([]uuid.UUID, error)
}
type Sender interface {
	Resume(context.Context, uuid.UUID) (*sendoperation.Operation, readmodel.Message, int64, error)
}
type Cleanup interface {
	RecoverExpired(context.Context) (int, error)
	RunBatch(context.Context) (int, error)
}
type Pool struct {
	recovery Recovery
	sender   Sender
	cleanup  Cleanup
	cfg      Config
	logger   *slog.Logger
	mu       sync.Mutex
	cancel   context.CancelFunc
	done     chan struct{}
}

func New(recovery Recovery, sender Sender, cleanup Cleanup, cfg Config, logger *slog.Logger) (*Pool, error) {
	if recovery == nil || sender == nil || cleanup == nil || logger == nil {
		return nil, fmt.Errorf("communication worker recovery, sender, cleanup and logger are required")
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &Pool{recovery: recovery, sender: sender, cleanup: cleanup, cfg: cfg, logger: logger, done: make(chan struct{})}, nil
}
func (*Pool) Name() string { return "communication-worker" }
func (p *Pool) Start(parent context.Context) error {
	if parent == nil {
		return fmt.Errorf("worker context is required")
	}
	ctx, cancel := context.WithCancel(parent)
	p.mu.Lock()
	if p.cancel != nil {
		p.mu.Unlock()
		cancel()
		return fmt.Errorf("communication worker already started")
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
		for _, step := range []struct {
			name string
			run  func(context.Context) (int, error)
		}{{"recover attachment leases", p.cleanup.RecoverExpired}, {"release deleted attachments", p.cleanup.RunBatch}} {
			operation, stop := context.WithTimeout(ctx, p.cfg.OperationTimeout)
			_, err := step.run(operation)
			stop()
			if err != nil && ctx.Err() == nil {
				p.logger.ErrorContext(ctx, step.name, "error", err)
			}
		}
		operation, stop := context.WithTimeout(ctx, p.cfg.OperationTimeout)
		ids, err := p.recovery.Claim(operation)
		stop()
		if err != nil && ctx.Err() == nil {
			p.logger.ErrorContext(ctx, "claim pending sends", "error", err)
		}
		queue := make(chan uuid.UUID, len(ids))
		for _, id := range ids {
			queue <- id
		}
		close(queue)
		var group sync.WaitGroup
		for range p.cfg.Concurrency {
			group.Go(func() {
				for id := range queue {
					if ctx.Err() != nil {
						return
					}
					operation, stop := context.WithTimeout(ctx, p.cfg.OperationTimeout)
					_, _, _, err := p.sender.Resume(operation, id)
					stop()
					if err != nil && ctx.Err() == nil {
						p.logger.ErrorContext(ctx, "recover message send", "operation_id", id, "error", err)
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
