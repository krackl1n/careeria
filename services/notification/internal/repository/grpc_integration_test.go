package repository_test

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
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/notification/v1"
	"github.com/krackl1n/careeria/grpc/interceptor"
	grpcserver "github.com/krackl1n/careeria/grpc/server"
	transport "github.com/krackl1n/careeria/services/notification/internal/transport/grpc"
	handler "github.com/krackl1n/careeria/services/notification/internal/transport/grpc/notification"
)

func grpcClient(t *testing.T, f *fixture) pb.NotificationServiceClient {
	t.Helper()
	h, err := handler.NewHandler(f.service, 10*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	m, err := interceptor.NewMetrics(interceptor.MetricsConfig{Namespace: "notification_test", Subsystem: "grpc"}, prometheus.NewRegistry())
	if err != nil {
		t.Fatal(err)
	}
	server, err := transport.NewServer(grpcserver.Config{Addr: ":0"}, slog.New(slog.NewTextHandler(io.Discard, nil)), m, h, nil)
	if err != nil {
		t.Fatal(err)
	}
	listener := bufconn.Listen(1 << 20)
	done := make(chan error, 1)
	go func() { done <- server.GRPC().Serve(listener) }()
	t.Cleanup(func() { server.GRPC().Stop(); _ = listener.Close(); <-done })
	connection, err := grpc.NewClient(
		"passthrough:///notification",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	return pb.NewNotificationServiceClient(connection)
}

func TestGRPCInterceptors(t *testing.T) {
	for _, tt := range []struct {
		name      string
		principal string
		size      int32
		want      codes.Code
	}{
		{"trusted", "actor", 10, codes.OK},
		{"missing", "", 10, codes.Unauthenticated},
		{"malformed", "invalid", 10, codes.Unauthenticated},
		{"validation", "actor", 0, codes.InvalidArgument},
		{"large page", "actor", 101, codes.InvalidArgument},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			client := grpcClient(t, f)
			ctx := t.Context()
			principal := tt.principal
			if principal == "actor" {
				principal = f.actor.String()
			}
			if principal != "" {
				ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs("x-principal-sub", principal))
			}
			_, err := client.GetInbox(ctx, &pb.GetInboxRequest{PageSize: tt.size})
			if status.Code(err) != tt.want {
				t.Fatalf("want %s, got %v", tt.want, err)
			}
		})
	}
}

func TestGRPCScheduleNotification(t *testing.T) {
	for _, tt := range []struct {
		name          string
		denied        bool
		invalid       bool
		malformedTime bool
		want          codes.Code
	}{
		{name: "valid"},
		{name: "denied", denied: true, want: codes.PermissionDenied},
		{name: "invalid", invalid: true, want: codes.InvalidArgument},
		{name: "invalid timestamp", malformedTime: true, want: codes.InvalidArgument},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			client := grpcClient(t, f)
			actor := f.actor
			if tt.denied {
				actor = uuid.New()
			}
			ctx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("x-principal-sub", actor.String()))
			req := &pb.ScheduleNotificationRequest{
				CreateRequestId:    uuid.NewString(),
				RecipientId:        f.recipient.String(),
				TemplateRevisionId: ruRevision.String(),
				Parameters:         map[string]string{"message": "hello"},
				ScheduledAt:        timestamppb.New(f.clock.Now()),
			}
			if tt.invalid {
				req.ScheduledAt = nil
			}
			if tt.malformedTime {
				req.ScheduledAt = &timestamppb.Timestamp{Seconds: 253402300800}
			}
			res, err := client.ScheduleNotification(ctx, req)
			if status.Code(err) != tt.want {
				t.Fatalf("want %s, got %v", tt.want, err)
			}
			if err == nil {
				if res.Job.Status != pb.DeliveryStatus_DELIVERY_STATUS_PENDING {
					t.Fatal("wrong status")
				}
				_, err = client.CancelNotification(ctx, &pb.CancelNotificationRequest{JobId: res.Job.Id, ExpectedVersion: 99})
				if status.Code(err) != codes.Aborted {
					t.Fatalf("conflict mapping: %v", err)
				}
			}
		})
	}
}

func TestGRPCConnectStream(t *testing.T) {
	for _, authenticated := range []bool{false, true} {
		name := "missing principal"
		if authenticated {
			name = "own stream"
		}
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			client := grpcClient(t, f)
			ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
			defer cancel()
			if authenticated {
				ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs("x-principal-sub", f.recipient.String()))
			}
			stream, err := client.ConnectStream(ctx, &pb.ConnectStreamRequest{})
			if err != nil {
				t.Fatal(err)
			}
			response, err := stream.Recv()
			if !authenticated {
				if status.Code(err) != codes.Unauthenticated {
					t.Fatal(err)
				}
				return
			}
			if err != nil || response.Kind != pb.InboxSignalKind_INBOX_SIGNAL_KIND_READY {
				t.Fatalf("ready: %v %v", response, err)
			}
			id := uuid.New()
			f.hub.Publish(uuid.New(), uuid.New())
			f.hub.Publish(f.recipient, id)
			for {
				response, err = stream.Recv()
				if err != nil {
					t.Fatal(err)
				}
				if response.Kind == pb.InboxSignalKind_INBOX_SIGNAL_KIND_NOTIFICATION_AVAILABLE {
					if response.NotificationId != id.String() {
						t.Fatal("foreign notification")
					}
					break
				}
			}
			response, err = stream.Recv()
			if err != nil || response.Kind != pb.InboxSignalKind_INBOX_SIGNAL_KIND_RESYNC_REQUIRED {
				t.Fatalf("resync: %v %v", response, err)
			}
		})
	}
}
