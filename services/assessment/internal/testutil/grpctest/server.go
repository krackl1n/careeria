package grpctest

import (
	"context"
	"io"
	"log/slog"
	"net"
	"testing"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/test/bufconn"

	"github.com/krackl1n/careeria/grpc/interceptor"
	grpcserver "github.com/krackl1n/careeria/grpc/server"
	transport "github.com/krackl1n/careeria/services/assessment/internal/transport/grpc"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/assessmenttemplate"
	"github.com/krackl1n/careeria/services/assessment/internal/transport/grpc/sessionexecution"
)

type Server struct {
	Conn     *grpc.ClientConn
	Registry *prometheus.Registry
	Server   *grpcserver.Server
}

func New(
	t *testing.T,
	templates assessmenttemplate.Service,
	sessions sessionexecution.Service,
	timeouts *interceptor.MethodTimeoutConfig,
) *Server {
	t.Helper()

	templateHandler, err := assessmenttemplate.NewHandler(templates, 20)
	if err != nil {
		t.Fatal(err)
	}

	sessionHandler, err := sessionexecution.NewHandler(sessions, 20)
	if err != nil {
		t.Fatal(err)
	}

	registry := prometheus.NewRegistry()
	metrics, err := interceptor.NewMetrics(interceptor.MetricsConfig{Subsystem: "assessment"}, registry)
	if err != nil {
		t.Fatal(err)
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	server, err := transport.NewServer(
		grpcserver.Config{Addr: "127.0.0.1:0"},
		logger, metrics, templateHandler, sessionHandler, timeouts,
	)
	if err != nil {
		t.Fatal(err)
	}

	listener := bufconn.Listen(1 << 20)
	stopped := make(chan error, 1)
	go func() { stopped <- server.GRPC().Serve(listener) }()
	t.Cleanup(func() {
		server.GRPC().Stop()
		_ = listener.Close()
		if err := <-stopped; err != nil && err != grpc.ErrServerStopped {
			t.Error(err)
		}
	})

	conn, err := grpc.NewClient("passthrough:///assessment-test",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return listener.DialContext(ctx)
		}),
	)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = conn.Close() })
	return &Server{Conn: conn, Registry: registry, Server: server}
}

func As(ctx context.Context, actor uuid.UUID) context.Context {
	return metadata.AppendToOutgoingContext(ctx, "x-principal-sub", actor.String())
}
