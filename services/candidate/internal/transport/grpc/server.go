package grpc

import (
	"fmt"
	"log/slog"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	"github.com/krackl1n/careeria/grpc/interceptor"
	grpcpreset "github.com/krackl1n/careeria/grpc/preset"
	grpcserver "github.com/krackl1n/careeria/grpc/server"
	"github.com/krackl1n/careeria/metrics"
	"github.com/krackl1n/careeria/services/candidate/internal/ports/service"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/candidate"
	"github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/principal"
	requestvalidation "github.com/krackl1n/careeria/services/candidate/internal/transport/grpc/validation"
	googlegrpc "google.golang.org/grpc"
)

// NewServer installs the interceptor chain and all Candidate protobuf services.
// The caller supplies use-case interfaces; the transport does not construct repositories.
func NewServer(cfg grpcserver.Config, logger *slog.Logger, m *metrics.Component, profiles service.CandidateProfile, resumes service.Resume, queries service.CandidateQuery) (*grpcserver.Server, error) {
	handler, err := candidate.NewHandler(profiles, resumes, queries)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, fmt.Errorf("candidate gRPC metrics component is required")
	}
	grpcMetrics, err := interceptor.NewMetrics(interceptor.MetricsConfig{Namespace: m.Namespace(), Subsystem: "candidate"}, m.Registry())
	if err != nil {
		return nil, fmt.Errorf("create candidate gRPC metrics: %w", err)
	}
	preset := grpcpreset.Server(grpcpreset.ServerConfig{Logger: logger, Metrics: grpcMetrics, ErrorResolver: ErrorResolver{}})
	unary := append(preset.Unary, principal.Unary, requestvalidation.Unary)
	server, err := grpcserver.New(cfg, grpcserver.WithUnaryInterceptors(unary...), grpcserver.WithStreamInterceptors(preset.Stream...), grpcserver.WithServerOptions(googlegrpc.StatsHandler(preset.StatsHandler)))
	if err != nil {
		return nil, err
	}
	pb.RegisterCandidateProfileServiceServer(server.GRPC(), handler)
	pb.RegisterResumeServiceServer(server.GRPC(), handler)
	pb.RegisterCandidateQueryServiceServer(server.GRPC(), handler)
	return server, nil
}
