package grpc

import (
	"fmt"
	"log/slog"

	"google.golang.org/grpc"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/notification/v1"
	"github.com/krackl1n/careeria/grpc/authentication"
	"github.com/krackl1n/careeria/grpc/interceptor"
	"github.com/krackl1n/careeria/grpc/matcher"
	"github.com/krackl1n/careeria/grpc/preset"
	grpcserver "github.com/krackl1n/careeria/grpc/server"
)

func NewServer(
	cfg grpcserver.Config,
	logger *slog.Logger,
	metrics *interceptor.Metrics,
	notifications pb.NotificationServiceServer,
	timeouts *interceptor.MethodTimeoutConfig,
) (*grpcserver.Server, error) {
	if notifications == nil {
		return nil, fmt.Errorf("notification gRPC handler is required")
	}

	if metrics == nil {
		return nil, fmt.Errorf("notification gRPC metrics are required")
	}

	if timeouts != nil && timeouts.Provider == nil {
		return nil, fmt.Errorf("notification gRPC timeout provider is required")
	}

	chain := preset.Server(preset.ServerConfig{
		Logger:        logger,
		Metrics:       metrics,
		ErrorResolver: NewErrorResolver(),
		Authentication: &interceptor.AuthenticationConfig{
			Authenticator: authentication.ForwardedPrincipal{},
			Matcher:       matcher.MatchServices(pb.NotificationService_ServiceDesc.ServiceName),
		},
		MethodTimeout: timeouts,
	})
	server, err := grpcserver.New(cfg,
		grpcserver.WithUnaryInterceptors(chain.Unary...),
		grpcserver.WithStreamInterceptors(chain.Stream...),
		grpcserver.WithServerOptions(grpc.StatsHandler(chain.StatsHandler)),
	)
	if err != nil {
		return nil, fmt.Errorf("create notification gRPC server: %w", err)
	}
	pb.RegisterNotificationServiceServer(server.GRPC(), notifications)
	return server, nil
}
