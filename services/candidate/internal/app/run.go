package app

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"

	sharedconfig "github.com/krackl1n/careeria/config"
	"github.com/krackl1n/careeria/logger"
	"github.com/krackl1n/careeria/metrics"
	"github.com/krackl1n/careeria/runtime"
	"github.com/krackl1n/careeria/services/candidate/internal/config"
	"github.com/krackl1n/careeria/shutdown"
)

func Run(parent context.Context) (err error) {
	ctx, cancel := signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM)
	defer cancel()
	var cfg config.Config
	if err := sharedconfig.LoadEnv("CANDIDATE", &cfg); err != nil {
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
