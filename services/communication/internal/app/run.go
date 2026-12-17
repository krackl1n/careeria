package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/krackl1n/careeria/runtime"
	"github.com/krackl1n/careeria/services/communication/internal/config"
	"github.com/krackl1n/careeria/shutdown"
)

func (a *App) Runtimes(ctx context.Context) ([]runtime.Component, error) {
	server, err := a.GRPCServer()
	if err != nil {
		return nil, err
	}
	worker, err := a.Worker(ctx)
	if err != nil {
		return nil, err
	}
	components := []runtime.Component{server, worker}
	metrics, err := a.Metrics()
	if err != nil {
		return nil, err
	}

	if metrics.Enabled() {
		components = append(components, metrics)
	}

	return components, nil
}

func Run(parent context.Context) (result error) {
	if parent == nil {
		return fmt.Errorf("communication context is required")
	}
	ctx, cancel := signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM)
	defer cancel()
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	dependencies, err := NewDependencies(ctx, cfg)
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, dependencies.Close()) }()
	application, err := New(dependencies)
	if err != nil {
		return err
	}
	components, err := application.Runtimes(ctx)
	if err != nil {
		return err
	}
	group, err := runtime.Start(components...)
	if err != nil {
		return fmt.Errorf("start communication service: %w", err)
	}
	dependencies.Logger.Info("starting communication service", "addr", cfg.GRPCServer.Addr)
	var serveErr error
	select {
	case <-ctx.Done():
	case result := <-group.Results():
		if ctx.Err() != nil {
			break
		}
		if result.Err != nil {
			serveErr = fmt.Errorf("communication runtime %q failed: %w", result.Name, result.Err)
		} else {
			serveErr = fmt.Errorf("communication runtime %q stopped unexpectedly", result.Name)
		}
	}
	stoppers := make([]shutdown.Component, len(components))
	for i, component := range components {
		stoppers[i] = component
	}

	return errors.Join(serveErr, shutdown.Run(context.Background(), cfg.Shutdown, stoppers...))
}
