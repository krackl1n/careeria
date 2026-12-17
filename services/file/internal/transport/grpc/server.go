package grpc

import (
	"fmt"
	"log/slog"

	"google.golang.org/grpc"

	adminpb "github.com/krackl1n/careeria/contracts/gen/careeria/file/admin/v1"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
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
	uploads pb.FileUploadServiceServer,
	bindings pb.FileBindingServiceServer,
	retention adminpb.FileRetentionServiceServer,
	timeouts *interceptor.MethodTimeoutConfig,
) (*grpcserver.Server, error) {
	if uploads == nil {
		return nil, fmt.Errorf("file upload gRPC handler is required")
	}

	if bindings == nil {
		return nil, fmt.Errorf("file binding gRPC handler is required")
	}

	if retention == nil {
		return nil, fmt.Errorf("file retention gRPC handler is required")
	}
	if metrics == nil {
		return nil, fmt.Errorf("file gRPC metrics are required")
	}

	if timeouts != nil && timeouts.Provider == nil {
		return nil, fmt.Errorf("file gRPC timeout provider is required")
	}

	chain := preset.Server(preset.ServerConfig{
		Logger:        logger,
		Metrics:       metrics,
		ErrorResolver: NewErrorResolver(),
		Authentication: &interceptor.AuthenticationConfig{
			Authenticator: authentication.ForwardedPrincipal{},
			Matcher:       matcher.MatchServices(pb.FileUploadService_ServiceDesc.ServiceName, pb.FileBindingService_ServiceDesc.ServiceName, adminpb.FileRetentionService_ServiceDesc.ServiceName),
		},
		MethodTimeout: timeouts,
	})
	server, err := grpcserver.New(cfg,
		grpcserver.WithUnaryInterceptors(chain.Unary...),
		grpcserver.WithStreamInterceptors(chain.Stream...),
		grpcserver.WithServerOptions(grpc.StatsHandler(chain.StatsHandler)),
	)
	if err != nil {
		return nil, fmt.Errorf("create file gRPC server: %w", err)
	}
	pb.RegisterFileUploadServiceServer(server.GRPC(), uploads)
	pb.RegisterFileBindingServiceServer(server.GRPC(), bindings)
	adminpb.RegisterFileRetentionServiceServer(server.GRPC(), retention)
	return server, nil
}
