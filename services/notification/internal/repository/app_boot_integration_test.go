package repository_test

import (
	"context"
	"net"
	"net/url"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/notification/v1"
	"github.com/krackl1n/careeria/runtime"
	"github.com/krackl1n/careeria/services/notification/internal/app"
	"github.com/krackl1n/careeria/services/notification/internal/config"
	"github.com/krackl1n/careeria/shutdown"
)

func TestApplicationBoot(t *testing.T) {
	for _, withStream := range []bool{false, true} {
		name := "worker"
		if withStream {
			name = "worker and stream"
		}
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			u, err := url.Parse(f.dsn)
			if err != nil {
				t.Fatal(err)
			}
			password, _ := u.User.Password()
			file, err := filepath.Abs("../../configs/config.yaml")
			if err != nil {
				t.Fatal(err)
			}
			t.Setenv("NOTIFICATION_CONFIG_FILE", file)
			t.Setenv("NOTIFICATION_POSTGRES_CONNECTION_HOST", u.Hostname())
			t.Setenv("NOTIFICATION_POSTGRES_CONNECTION_PORT", u.Port())
			t.Setenv("NOTIFICATION_POSTGRES_CONNECTION_USER", u.User.Username())
			t.Setenv("NOTIFICATION_POSTGRES_CONNECTION_PASSWORD", password)
			t.Setenv("NOTIFICATION_POSTGRES_CONNECTION_DATABASE", u.Path[1:])
			cfg, err := config.Load()
			if err != nil {
				t.Fatal(err)
			}
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			addr := listener.Addr().String()
			_ = listener.Close()
			cfg.GRPCServer.Addr = addr
			cfg.Metrics.Enabled = false
			cfg.AccessPolicy.Senders = []string{f.actor.String()}
			cfg.AccessPolicy.AllowAnyRecipient = true
			cfg.Worker.PollInterval = 10 * time.Millisecond
			cfg.Logger.Level = "error"
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			deps, err := app.NewDependencies(ctx, cfg)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := deps.Close(); err != nil {
					t.Error(err)
				}
			})
			application, err := app.New(deps)
			if err != nil {
				t.Fatal(err)
			}
			components, err := application.Runtimes(ctx)
			if err != nil {
				t.Fatal(err)
			}
			group, err := runtime.Start(components...)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				cancel()
				stop, finish := context.WithTimeout(context.Background(), 3*time.Second)
				defer finish()
				stoppers := make([]shutdown.Component, len(components))
				for i, c := range components {
					stoppers[i] = c
				}
				if err := shutdown.Run(stop, shutdown.Config{Timeout: 2 * time.Second}, stoppers...); err != nil {
					t.Error(err)
				}
				if err := group.Wait(stop); err != nil {
					t.Error(err)
				}
			})
			connection, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
			if err != nil {
				t.Fatal(err)
			}
			defer connection.Close()
			client := pb.NewNotificationServiceClient(connection)
			request, cancelRequest := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancelRequest()
			actor := metadata.NewOutgoingContext(request, metadata.Pairs("x-principal-sub", f.actor.String()))
			recipient := metadata.NewOutgoingContext(request, metadata.Pairs("x-principal-sub", f.recipient.String()))
			if withStream {
				live, err := client.ConnectStream(recipient, &pb.ConnectStreamRequest{})
				if err != nil {
					t.Fatal(err)
				}
				signal, err := live.Recv()
				if err != nil || signal.Kind != pb.InboxSignalKind_INBOX_SIGNAL_KIND_READY {
					t.Fatalf("stream boot: %v %v", signal, err)
				}
			}
			response, err := client.ScheduleNotification(
				actor,
				&pb.ScheduleNotificationRequest{
					CreateRequestId:    uuid.NewString(),
					RecipientId:        f.recipient.String(),
					TemplateRevisionId: ruRevision.String(),
					Parameters:         map[string]string{"message": "boot works"},
					ScheduledAt:        timestamppb.Now(),
				},
			)
			if err != nil {
				t.Fatal(err)
			}
			for {
				page, err := client.GetInbox(recipient, &pb.GetInboxRequest{PageSize: 10})
				if err != nil {
					t.Fatal(err)
				}
				if len(page.Notifications) == 1 {
					if page.Notifications[0].DeliveryJobId != response.Job.Id || page.Notifications[0].Body != "boot works" {
						t.Fatal("wrong delivery")
					}
					break
				}
				if request.Err() != nil {
					t.Fatal("worker did not deliver")
				}
				time.Sleep(10 * time.Millisecond)
			}
		})
	}
}
