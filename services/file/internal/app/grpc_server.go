package app

import (
	"fmt"
	"time"

	"github.com/krackl1n/careeria/grpc/interceptor"
	grpcserver "github.com/krackl1n/careeria/grpc/server"
	transport "github.com/krackl1n/careeria/services/file/internal/transport/grpc"
	"github.com/krackl1n/careeria/services/file/internal/transport/grpc/fileretention"
)

type requestTimeout time.Duration

func (t requestTimeout) Timeout(string) time.Duration { return time.Duration(t) }
func (a *App) GRPCServer() (*grpcserver.Server, error) {
	if a.grpcServer != nil {
		return a.grpcServer, nil
	}
	uploads, err := a.UploadHandler()
	if err != nil {
		return nil, fmt.Errorf("initialize file upload handler: %w", err)
	}
	bindings, err := a.BindingHandler()
	if err != nil {
		return nil, fmt.Errorf("initialize file binding handler: %w", err)
	}
	service, err := a.Binding()
	if err != nil {
		return nil, err
	}
	retention, err := fileretention.NewHandler(service, a.callers)
	if err != nil {
		return nil, fmt.Errorf("initialize file retention handler: %w", err)
	}
	metrics, err := a.GRPCMetrics()
	if err != nil {
		return nil, err
	}
	server, err := transport.NewServer(
		a.dependencies.Config.GRPCServer,
		a.dependencies.Logger,
		metrics,
		uploads,
		bindings,
		retention,
		&interceptor.MethodTimeoutConfig{Provider: requestTimeout(a.dependencies.Config.RequestTimeout)},
	)
	if err != nil {
		return nil, err
	}
	a.grpcServer = server
	return server, nil
}
