package app

import (
	"fmt"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/vacancy/v1"
	"github.com/krackl1n/careeria/grpc/authentication"
	"github.com/krackl1n/careeria/grpc/interceptor"
	grpcserver "github.com/krackl1n/careeria/grpc/server"
	transport "github.com/krackl1n/careeria/services/vacancy/internal/transport/grpc"
)

func (a *App) GRPCServer() (*grpcserver.Server, error) {
	if a.grpcServer != nil {
		return a.grpcServer, nil
	}

	handler, err := a.VacancyHandler()
	if err != nil {
		return nil, fmt.Errorf("initialize vacancy handler: %w", err)
	}

	queryHandler, err := a.VacancyQueryHandler()
	if err != nil {
		return nil, fmt.Errorf("initialize vacancy query handler: %w", err)
	}

	cfg, logger := a.dependencies.Config, a.dependencies.Logger
	server, err := grpcserver.New(cfg.GRPCServer, grpcserver.WithUnaryInterceptors(
		interceptor.UnaryRecovery(logger, nil),
		interceptor.UnaryRequestID(interceptor.RequestIDConfig{}),
		interceptor.UnaryLogging(logger),
		interceptor.UnaryErrorMapping(logger, transport.ErrorResolver{}),
		interceptor.UnaryValidation(),
		interceptor.UnaryAuthentication(interceptor.AuthenticationConfig{
			Authenticator:  authentication.ForwardedPrincipal{Optional: true},
			AllowAnonymous: true,
		}),
	), grpcserver.WithStreamInterceptors(
		interceptor.StreamRecovery(logger, nil),
		interceptor.StreamRequestID(interceptor.RequestIDConfig{}),
		interceptor.StreamLogging(logger),
		interceptor.StreamErrorMapping(logger, transport.ErrorResolver{}),
		interceptor.StreamValidation(),
	))
	if err != nil {
		return nil, err
	}

	pb.RegisterVacancyServiceServer(server.GRPC(), handler)
	pb.RegisterVacancyQueryServiceServer(server.GRPC(), queryHandler)
	a.grpcServer = server
	return server, nil
}
