package runtime

import (
	"context"
	"log/slog"
	"time"
)

// Periodic runs a bounded maintenance batch at a time. A failed batch is
// retried on the next tick without stopping the request server.
type Periodic struct {
	name     string
	ctx      context.Context
	cancel   context.CancelFunc
	done     chan struct{}
	interval time.Duration
	logger   *slog.Logger
	run      func(context.Context) error
}

func NewPeriodic(ctx context.Context, name string, interval time.Duration, logger *slog.Logger, run func(context.Context) error) *Periodic {
	ctx, cancel := context.WithCancel(ctx)
	return &Periodic{name: name, ctx: ctx, cancel: cancel, done: make(chan struct{}), interval: interval, logger: logger, run: run}
}
func (p *Periodic) Name() string { return p.name }
func (p *Periodic) Start() error {
	defer close(p.done)
	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()
	for p.ctx.Err() == nil {
		ctx, cancel := context.WithTimeout(p.ctx, 30*time.Second)
		err := p.run(ctx)
		cancel()
		if err != nil && p.ctx.Err() == nil {
			p.logger.Error("maintenance batch failed", "worker", p.name, "error", err)
		}
		select {
		case <-p.ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
	return nil
}
func (p *Periodic) Shutdown(ctx context.Context) error {
	p.cancel()
	select {
	case <-p.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
