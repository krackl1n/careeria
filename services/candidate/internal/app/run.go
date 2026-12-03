package app

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"

	"github.com/krackl1n/careeria/logger"
	"github.com/krackl1n/careeria/metrics"
	"github.com/krackl1n/careeria/runtime"
	"github.com/krackl1n/careeria/services/candidate/internal/config"
	"github.com/krackl1n/careeria/shutdown"
)

// Run boots infrastructure. Business RPC registration follows with the transport layer.
func Run(parent context.Context) (err error) {
	ctx, cancel := signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM)
	defer cancel()
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := logger.New(cfg.Logger, nil)
	deps, err := NewDependencies(ctx, cfg)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, deps.Close()) }()
	m, err := metrics.New(cfg.Metrics)
	if err != nil {
		return err
	}
	log.Info("candidate infrastructure initialized; business RPCs are not registered yet")
	if !m.Enabled() {
		<-ctx.Done()
		return nil
	}
	group, err := runtime.Start(m)
	if err != nil {
		return err
	}
	select {
	case result := <-group.Results():
		err = result.Err
	case <-ctx.Done():
	}
	return errors.Join(err, shutdown.Run(context.Background(), cfg.Shutdown, m))
}
