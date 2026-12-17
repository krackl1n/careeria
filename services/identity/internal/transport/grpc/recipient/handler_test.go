package recipient_test

import (
	"context"
	"io"
	"log/slog"
	"net"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/identity/admin/v1"
	"github.com/krackl1n/careeria/grpc/interceptor"
	"github.com/krackl1n/careeria/grpc/matcher"
	"github.com/krackl1n/careeria/grpc/preset"
	"github.com/krackl1n/careeria/services/identity/internal/domain/identity"
	"github.com/krackl1n/careeria/services/identity/internal/integrations/serviceauth"
	transport "github.com/krackl1n/careeria/services/identity/internal/transport/grpc"
	handler "github.com/krackl1n/careeria/services/identity/internal/transport/grpc/recipient"
	recipientcase "github.com/krackl1n/careeria/services/identity/internal/usecase/recipient"
)

type repository struct {
	entity *identity.Identity
	calls  int
}

func (r *repository) Get(context.Context, identity.ID) (*identity.Identity, error) {
	r.calls++
	return r.entity, nil
}

func TestGetRecipientEmail(t *testing.T) {
	for _, tt := range []struct {
		name      string
		token     []string
		requestID string
		disabled  bool
		want      codes.Code
	}{
		{name: "authorized", token: []string{"Bearer service-secret"}},
		{name: "missing credentials", want: codes.Unauthenticated},
		{name: "bad credentials", token: []string{"Bearer invalid"}, want: codes.Unauthenticated},
		{name: "duplicated credentials", token: []string{"Bearer service-secret", "Bearer service-secret"}, want: codes.Unauthenticated},
		{name: "invalid request", token: []string{"Bearer service-secret"}, requestID: "invalid", want: codes.InvalidArgument},
		{name: "disabled", token: []string{"Bearer service-secret"}, disabled: true, want: codes.FailedPrecondition},
	} {
		t.Run(tt.name, func(t *testing.T) {
			now := time.Now()
			id := uuid.New()
			repo := &repository{entity: &identity.Identity{
				ID:     identity.ID(id),
				Status: identity.StatusActive,
				Emails: []identity.Email{{Address: identity.EmailAddress("recipient@example.com"), IsPrimary: true, VerifiedAt: &now}},
			}}
			if tt.disabled {
				repo.entity.Status = identity.StatusDisabled
			}
			service, err := recipientcase.NewService(repo)
			if err != nil {
				t.Fatal(err)
			}
			h, err := handler.NewHandler(service)
			if err != nil {
				t.Fatal(err)
			}
			metrics, err := interceptor.NewMetrics(interceptor.MetricsConfig{Namespace: "recipient_test", Subsystem: "grpc"}, prometheus.NewRegistry())
			if err != nil {
				t.Fatal(err)
			}
			chain := preset.Server(preset.ServerConfig{
				Logger:        slog.New(slog.NewTextHandler(io.Discard, nil)),
				Metrics:       metrics,
				ErrorResolver: transport.NewErrorResolver(),
				Authentication: &interceptor.AuthenticationConfig{
					Authenticator: serviceauth.RecipientAuthenticator{Token: "service-secret"},
					Matcher:       matcher.MatchServices(pb.IdentityRecipientService_ServiceDesc.ServiceName),
				},
			})
			server := grpc.NewServer(grpc.ChainUnaryInterceptor(chain.Unary...))
			pb.RegisterIdentityRecipientServiceServer(server, h)
			listener := bufconn.Listen(1 << 20)
			done := make(chan error, 1)
			go func() { done <- server.Serve(listener) }()
			defer func() { server.Stop(); _ = listener.Close(); <-done }()
			conn, err := grpc.NewClient(
				"passthrough:///identity",
				grpc.WithTransportCredentials(insecure.NewCredentials()),
				grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }),
			)
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			ctx := metadata.NewOutgoingContext(t.Context(), metadata.MD{"authorization": tt.token})
			requested := id.String()
			if tt.requestID != "" {
				requested = tt.requestID
			}
			response, err := pb.NewIdentityRecipientServiceClient(conn).GetRecipientEmail(ctx, &pb.GetRecipientEmailRequest{IdentityId: requested})
			if status.Code(err) != tt.want {
				t.Fatalf("want %s, got %v", tt.want, err)
			}
			if err == nil && (response.IdentityId != id.String() || response.Email != "recipient@example.com") {
				t.Fatal("wrong recipient response")
			}
			if (tt.want == codes.Unauthenticated || tt.want == codes.InvalidArgument) && repo.calls != 0 {
				t.Fatal("unauthorized or invalid request reached repository")
			}
		})
	}
}
