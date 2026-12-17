package app

import (
	"context"
	"errors"
	"github.com/krackl1n/careeria/services/candidate/internal/worker"
	"os"
	"os/signal"
	"syscall"

	"github.com/krackl1n/careeria/logger"
	"github.com/krackl1n/careeria/metrics"
	"github.com/krackl1n/careeria/runtime"
	"github.com/krackl1n/careeria/services/candidate/internal/config"
	"github.com/krackl1n/careeria/services/candidate/internal/integrations/authorization"
	fileclient "github.com/krackl1n/careeria/services/candidate/internal/integrations/file"
	"github.com/krackl1n/careeria/shutdown"
)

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

	application, err := New(deps, WithAuthorization(authorization.Authorizer{Client: deps.Authorization}))
	if err != nil {
		return err
	}
	provider, err := fileclient.NewGRPCProvider(deps.FileConnection, application.ResumeVersions(), application.Resumes())
	if err != nil {
		return err
	}
	application.files, err = fileclient.New(provider)
	if err != nil {
		return err
	}
	handlers, err := application.Handlers()
	if err != nil {
		return err
	}
	server, err := NewGRPCServer(cfg, log, handlers, m)
	if err != nil {
		return err
	}
	cleanup, err := application.Cleanup()
	if err != nil {
		return err
	}
	cleanupWorker, err := worker.New(cleanup, cfg.Worker, log)
	if err != nil {
		return err
	}
	workerComponent, err := runtime.NewContextComponent(ctx, cleanupWorker)
	if err != nil {
		return err
	}
	components := []runtime.Component{server, workerComponent}
	if m.Enabled() {
		components = append(components, m)
	}
	log.Info("starting candidate service", "addr", cfg.GRPCServer.Addr)

	group, err := runtime.Start(components...)
	if err != nil {
		return err
	}

	select {
	case result := <-group.Results():
		err = result.Err
	case <-ctx.Done():
	}
	stoppers := make([]shutdown.Component, len(components))
	for i, component := range components {
		stoppers[i] = component
	}
	return errors.Join(err, shutdown.Run(context.Background(), cfg.Shutdown, stoppers...))
}
