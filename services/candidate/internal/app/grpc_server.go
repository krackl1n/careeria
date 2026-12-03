package app

import (
	"fmt"
	"log/slog"

	grpcserver "github.com/krackl1n/careeria/grpc/server"
	"github.com/krackl1n/careeria/metrics"
	"github.com/krackl1n/careeria/services/candidate/internal/config"
	transport "github.com/krackl1n/careeria/services/candidate/internal/transport/grpc"
)

func NewGRPCServer(cfg config.Config, logger *slog.Logger, services *Services, m *metrics.Component) (*grpcserver.Server, error) {
	if services == nil {
		return nil, fmt.Errorf("candidate services are required")
	}
	return transport.NewServer(cfg.GRPCServer, logger, m, services.Profile, services.Resume, services.Query)
}
