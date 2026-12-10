package grpc

import (
	"fmt"
	"log/slog"

	"google.golang.org/grpc"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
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
	companies pb.CompanyServiceServer,
	memberships pb.MembershipServiceServer,
	timeouts *interceptor.MethodTimeoutConfig,
) (*grpcserver.Server, error) {
	if companies == nil {
		return nil, fmt.Errorf("company gRPC handler is required")
	}

	if memberships == nil {
		return nil, fmt.Errorf("membership gRPC handler is required")
	}

	if metrics == nil {
		return nil, fmt.Errorf("company gRPC metrics are required")
	}

	if timeouts != nil && timeouts.Provider == nil {
		return nil, fmt.Errorf("company gRPC timeout provider is required")
	}

	chain := preset.Server(preset.ServerConfig{
		Logger:        logger,
		Metrics:       metrics,
		ErrorResolver: NewErrorResolver(),
		Authentication: &interceptor.AuthenticationConfig{
			Authenticator: authentication.ForwardedPrincipal{},
			Matcher:       matcher.MatchServices(pb.CompanyService_ServiceDesc.ServiceName, pb.MembershipService_ServiceDesc.ServiceName),
		},
		MethodTimeout: timeouts,
	})
	server, err := grpcserver.New(cfg,
		grpcserver.WithUnaryInterceptors(chain.Unary...),
		grpcserver.WithStreamInterceptors(chain.Stream...),
		grpcserver.WithServerOptions(grpc.StatsHandler(chain.StatsHandler)),
	)
	if err != nil {
		return nil, fmt.Errorf("create company gRPC server: %w", err)
	}
	pb.RegisterCompanyServiceServer(server.GRPC(), companies)
	pb.RegisterMembershipServiceServer(server.GRPC(), memberships)
	return server, nil
}
