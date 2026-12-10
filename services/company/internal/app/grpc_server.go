package app

import (
	"fmt"
	"time"

	"github.com/krackl1n/careeria/grpc/interceptor"
	grpcserver "github.com/krackl1n/careeria/grpc/server"
	transport "github.com/krackl1n/careeria/services/company/internal/transport/grpc"
)

type requestTimeout time.Duration

func (t requestTimeout) Timeout(string) time.Duration { return time.Duration(t) }
func (a *App) GRPCServer() (*grpcserver.Server, error) {
	if a.grpcServer != nil {
		return a.grpcServer, nil
	}
	companies, err := a.CompanyHandler()
	if err != nil {
		return nil, fmt.Errorf("initialize company handler: %w", err)
	}
	memberships, err := a.MembershipHandler()
	if err != nil {
		return nil, fmt.Errorf("initialize membership handler: %w", err)
	}
	metrics, err := a.GRPCMetrics()
	if err != nil {
		return nil, err
	}
	server, err := transport.NewServer(
		a.dependencies.Config.GRPCServer,
		a.dependencies.Logger,
		metrics,
		companies,
		memberships,
		&interceptor.MethodTimeoutConfig{Provider: requestTimeout(a.dependencies.Config.RequestTimeout)},
	)
	if err != nil {
		return nil, err
	}
	a.grpcServer = server
	return server, nil
}
