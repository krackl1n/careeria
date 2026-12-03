package app

import (
	"fmt"
	"log/slog"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/grpc/interceptor"
	grpcpreset "github.com/krackl1n/careeria/grpc/preset"
	grpcserver "github.com/krackl1n/careeria/grpc/server"
	"github.com/krackl1n/careeria/metrics"
	"github.com/krackl1n/careeria/services/candidate/internal/config"
	transport "github.com/krackl1n/careeria/services/candidate/internal/transport/grpc"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
	requestvalidation "github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/validation"
	googlegrpc "google.golang.org/grpc"
)

func NewGRPCServer(cfg config.Config, logger *slog.Logger, handlers Handlers, m *metrics.Component) (*grpcserver.Server, error) {
	for _, validate := range []func() error{cfg.Profile.Validate, cfg.Skills.Validate, cfg.Preferences.Validate} {
		if err := validate(); err != nil {
			return nil, fmt.Errorf("validate candidate collection limits: %w", err)
		}
	}

	if handlers.Profile == nil || handlers.Query == nil || handlers.Resume == nil {
		return nil, fmt.Errorf("candidate handlers are required")
	}

	if m == nil {
		return nil, fmt.Errorf("candidate gRPC metrics component is required")
	}

	grpcMetrics, err := interceptor.NewMetrics(interceptor.MetricsConfig{
		Namespace: m.Namespace(),
		Subsystem: "candidate",
	}, m.Registry())
	if err != nil {
		return nil, fmt.Errorf("create candidate gRPC metrics: %w", err)
	}

	preset := grpcpreset.Server(grpcpreset.ServerConfig{
		Logger:        logger,
		Metrics:       grpcMetrics,
		ErrorResolver: transport.ErrorResolver{},
	})
	unary := append(preset.Unary, principal.Unary, requestvalidation.Unary, requestvalidation.Collections(cfg.Profile, cfg.Skills, cfg.Preferences))
	server, err := grpcserver.New(cfg.GRPCServer, grpcserver.WithUnaryInterceptors(unary...), grpcserver.WithStreamInterceptors(preset.Stream...), grpcserver.WithServerOptions(googlegrpc.StatsHandler(preset.StatsHandler)))
	if err != nil {
		return nil, err
	}

	pb.RegisterCandidateProfileServiceServer(server.GRPC(), handlers.Profile)
	pb.RegisterResumeServiceServer(server.GRPC(), handlers.Resume)
	pb.RegisterCandidateQueryServiceServer(server.GRPC(), handlers.Query)
	return server, nil
}
