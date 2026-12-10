package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/krackl1n/careeria/runtime"
	"github.com/krackl1n/careeria/services/vacancy/internal/config"
	"github.com/krackl1n/careeria/shutdown"
)

func Run(parent context.Context) (err error) {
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

	defer func() { err = errors.Join(err, dependencies.Close()) }()
	application, err := New(dependencies)
	if err != nil {
		return err
	}

	server, err := application.GRPCServer()
	if err != nil {
		return fmt.Errorf("initialize gRPC server: %w", err)
	}

	group, err := runtime.Start(server)
	if err != nil {
		return fmt.Errorf("start vacancy service: %w", err)
	}

	dependencies.Logger.Info("starting vacancy service", "addr", cfg.GRPCServer.Addr)

	var serveErr error
	select {
	case result := <-group.Results():
		serveErr = result.Err
	case <-ctx.Done():
	}

	return errors.Join(serveErr, shutdown.Run(context.Background(), cfg.Shutdown, server))
}
