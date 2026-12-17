package app

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	fgapb "github.com/openfga/api/proto/openfga/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/communication/v1"
	identitypb "github.com/krackl1n/careeria/contracts/gen/careeria/identity/admin/v1"
	"github.com/krackl1n/careeria/migration"
	"github.com/krackl1n/careeria/services/communication/db"
)

type upstream struct {
	fgapb.UnimplementedOpenFGAServiceServer
	identitypb.UnimplementedIdentityDirectoryServiceServer
	denied  bool
	missing bool
}

func (s *upstream) GetStore(context.Context, *fgapb.GetStoreRequest) (*fgapb.GetStoreResponse, error) {
	return &fgapb.GetStoreResponse{}, nil
}
func (s *upstream) Check(context.Context, *fgapb.CheckRequest) (*fgapb.CheckResponse, error) {
	return &fgapb.CheckResponse{Allowed: !s.denied}, nil
}
func (s *upstream) RequireActiveIdentities(ctx context.Context, req *identitypb.RequireActiveIdentitiesRequest) (*identitypb.RequireActiveIdentitiesResponse, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	if len(md.Get("authorization")) != 1 || md.Get("authorization")[0] != "Bearer test-directory-secret" {
		return nil, status.Error(codes.Unauthenticated, "wrong directory credentials")
	}
	if s.missing {
		return nil, status.Error(codes.NotFound, "inactive identity")
	}
	if len(req.IdentityIds) != 2 {
		return nil, status.Error(codes.InvalidArgument, "expected both participants")
	}
	return &identitypb.RequireActiveIdentitiesResponse{}, nil
}

func runEnvironment(t *testing.T, server *upstream) string {
	t.Helper()
	dsn := os.Getenv("COMMUNICATION_TEST_DSN")
	if dsn == "" {
		t.Skip("COMMUNICATION_TEST_DSN is not set")
	}
	admin, err := pgx.Connect(t.Context(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = admin.Close(context.Background()) })
	name := "communication_app_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err := admin.Exec(t.Context(), "CREATE DATABASE "+pgx.Identifier{name}.Sanitize()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = admin.Exec(context.Background(), "DROP DATABASE "+pgx.Identifier{name}.Sanitize()+" WITH (FORCE)")
	})
	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	parsed.Path = "/" + name
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if err := migration.Run(t.Context(), logger, migration.Config{DSN: parsed.String(), ServiceName: "communication", Timeout: time.Minute, FS: db.Migrations()}, migration.CommandUp); err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	rpc := grpc.NewServer()
	fgapb.RegisterOpenFGAServiceServer(rpc, server)
	identitypb.RegisterIdentityDirectoryServiceServer(rpc, server)
	done := make(chan error, 1)
	go func() { done <- rpc.Serve(listener) }()
	t.Cleanup(func() { rpc.Stop(); _ = listener.Close(); <-done })
	available, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := available.Addr().String()
	_ = available.Close()
	file, err := filepath.Abs("../../configs/config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	password, _ := parsed.User.Password()
	port := parsed.Port()
	if port == "" {
		port = strconv.Itoa(5432)
	}
	for key, value := range map[string]string{
		"COMMUNICATION_CONFIG_FILE":              file,
		"COMMUNICATION_POSTGRES_CONNECTION_HOST": parsed.Hostname(), "COMMUNICATION_POSTGRES_CONNECTION_PORT": port,
		"COMMUNICATION_POSTGRES_CONNECTION_USER": parsed.User.Username(), "COMMUNICATION_POSTGRES_CONNECTION_PASSWORD": password, "COMMUNICATION_POSTGRES_CONNECTION_DATABASE": name,
		"COMMUNICATION_AUTHORIZATION_CLIENT_TARGET": listener.Addr().String(), "COMMUNICATION_AUTHORIZATION_STORE_ID": "01ARZ3NDEKTSV4RRFFQ69G5FAV", "COMMUNICATION_AUTHORIZATION_AUTHORIZATION_MODEL_ID": "01ARZ3NDEKTSV4RRFFQ69G5FAV",
		"COMMUNICATION_IDENTITY_CLIENT_TARGET": listener.Addr().String(), "COMMUNICATION_HIRING_CLIENT_TARGET": listener.Addr().String(), "COMMUNICATION_FILE_CLIENT_TARGET": listener.Addr().String(),
		"COMMUNICATION_IDENTITY_TOKEN": "test-directory-secret", "COMMUNICATION_SERVICE_IDENTITIES": `{"communication":"11111111-1111-4111-8111-111111111111"}`,
		"COMMUNICATION_GRPC_SERVER_ADDR": addr, "COMMUNICATION_METRICS_ENABLED": "false", "COMMUNICATION_LOGGER_LEVEL": "error",
	} {
		t.Setenv(key, value)
	}
	return addr
}

func TestRun(t *testing.T) {
	for _, tc := range []struct {
		name    string
		denied  bool
		missing bool
		want    codes.Code
	}{{name: "start, create, send and graceful shutdown"}, {name: "OpenFGA denial", denied: true, want: codes.PermissionDenied}, {name: "inactive peer", missing: true, want: codes.NotFound}} {
		t.Run(tc.name, func(t *testing.T) {
			addr := runEnvironment(t, &upstream{denied: tc.denied, missing: tc.missing})
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			stopped := make(chan error, 1)
			go func() { stopped <- Run(ctx) }()
			t.Cleanup(func() {
				cancel()
				select {
				case err := <-stopped:
					if err != nil {
						t.Errorf("Run shutdown: %v", err)
					}
				case <-time.After(5 * time.Second):
					t.Error("Run did not stop")
				}
			})
			conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			call, stop := context.WithTimeout(t.Context(), 5*time.Second)
			defer stop()
			actor := uuid.NewString()
			call = metadata.NewOutgoingContext(call, metadata.Pairs("x-principal-sub", actor))
			conversations := pb.NewConversationServiceClient(conn)
			created, err := conversations.CreateDirectConversation(call, &pb.CreateDirectConversationRequest{OperationId: uuid.NewString(), PeerIdentityId: uuid.NewString()}, grpc.WaitForReady(true))
			if status.Code(err) != tc.want {
				select {
				case runErr := <-stopped:
					stopped <- runErr
					t.Fatalf("Run: %v; RPC: %v", runErr, err)
				default:
					t.Fatalf("create: %v", err)
				}
			}
			if err != nil {
				return
			}
			sent, err := pb.NewMessagingServiceClient(conn).SendMessage(call, &pb.SendMessageRequest{ConversationId: created.Conversation.Id, OperationId: uuid.NewString(), ExpectedConversationVersion: created.Conversation.Version, Content: "application startup smoke test"})
			if err != nil {
				t.Fatal(err)
			}
			if sent.Message == nil || sent.Message.Message.Content != "application startup smoke test" {
				t.Fatal("message was not persisted")
			}
			outsider := metadata.NewOutgoingContext(call, metadata.Pairs("x-principal-sub", uuid.NewString()))
			_, err = conversations.GetConversation(outsider, &pb.GetConversationRequest{ConversationId: created.Conversation.Id})
			if status.Code(err) != codes.NotFound {
				t.Fatalf("local membership guard failed: %v", err)
			}
		})
	}
}
