package worker

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/notification/internal/domain/job"
)

type Config struct {
	Concurrency      int
	RecoveryBatch    int
	PollInterval     time.Duration
	OperationTimeout time.Duration
}

func (c Config) Validate() error {
	if c.Concurrency < 1 || c.RecoveryBatch < 1 || c.PollInterval <= 0 || c.OperationTimeout <= 0 {
		return fmt.Errorf("notification worker settings must be positive")
	}
	return nil
}

type Service interface {
	FetchPending(context.Context, int) ([]*job.Job, error)
	RecoverLeases(context.Context, int) error
	Execute(context.Context, uuid.UUID, uuid.UUID) error
}

type Pool struct {
	service Service
	config  Config
	logger  *slog.Logger
	mu      sync.Mutex
	cancel  context.CancelFunc
	done    chan struct{}
}

func New(s Service, c Config, logger *slog.Logger) (*Pool, error) {
	if s == nil || logger == nil {
		return nil, fmt.Errorf("notification worker service and logger are required")
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	return &Pool{service: s, config: c, logger: logger, done: make(chan struct{})}, nil
}

func (*Pool) Name() string { return "notification-worker" }
func (p *Pool) Start(parent context.Context) error {
	ctx, cancel := context.WithCancel(parent)
	p.mu.Lock()
	p.cancel = cancel
	p.mu.Unlock()
	defer cancel()
	defer close(p.done)
	results := make(chan struct{}, p.config.Concurrency)
	active := 0
	defer func() {
		cancel()
		for active > 0 {
			<-results
			active--
		}
	}()
	timer := time.NewTicker(p.config.PollInterval)
	defer timer.Stop()
	for {
		op, stop := context.WithTimeout(ctx, p.config.OperationTimeout)
		if err := p.service.RecoverLeases(op, p.config.RecoveryBatch); err != nil && ctx.Err() == nil {
			p.logger.ErrorContext(ctx, "recover notification leases failed", "error", err)
		}
		if active < p.config.Concurrency {
			jobs, err := p.service.FetchPending(op, p.config.Concurrency-active)
			if err != nil {
				if ctx.Err() == nil {
					p.logger.ErrorContext(ctx, "claim notification jobs failed", "error", err)
				}
			} else {
				for _, entity := range jobs {
					active++
					go func(e *job.Job) {
						defer func() { results <- struct{}{} }()
						delivery, done := context.WithTimeout(ctx, p.config.OperationTimeout)
						defer done()
						if err := p.service.Execute(delivery, e.ID, e.LeaseToken); err != nil && ctx.Err() == nil {
							p.logger.ErrorContext(delivery, "execute notification failed", "job_id", e.ID, "error", err)
						}
					}(entity)
				}
			}
		}
		stop()
		select {
		case <-ctx.Done():
			return nil
		case <-timer.C:
		case <-results:
			active--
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
