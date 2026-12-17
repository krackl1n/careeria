package repository_test

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	openfgav1 "github.com/openfga/api/proto/openfga/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	identitypb "github.com/krackl1n/careeria/contracts/gen/careeria/identity/admin/v1"
	"github.com/krackl1n/careeria/services/company/internal/app"
)

type bootOpenFGA struct {
	openfgav1.UnimplementedOpenFGAServiceServer
	actor uuid.UUID
}

func (s *bootOpenFGA) GetStore(_ context.Context, req *openfgav1.GetStoreRequest) (*openfgav1.GetStoreResponse, error) {
	return &openfgav1.GetStoreResponse{Id: req.StoreId, Name: "company-test"}, nil
}

func (s *bootOpenFGA) Check(_ context.Context, req *openfgav1.CheckRequest) (*openfgav1.CheckResponse, error) {
	return &openfgav1.CheckResponse{Allowed: req.GetTupleKey().GetUser() == "user:"+s.actor.String()}, nil
}

type bootDirectory struct {
	identitypb.UnimplementedIdentityDirectoryServiceServer
}

func (*bootDirectory) RequireActiveIdentities(ctx context.Context, _ *identitypb.RequireActiveIdentitiesRequest) (*identitypb.RequireActiveIdentitiesResponse, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	credentials := md.Get("authorization")
	if len(credentials) != 1 || credentials[0] != "Bearer boot-directory-credential" {
		return nil, status.Error(codes.Unauthenticated, "service credential is required")
	}
	return &identitypb.RequireActiveIdentitiesResponse{}, nil
}

func bootEnvironment(t *testing.T, d *database) {
	t.Helper()
	for _, entry := range os.Environ() {
		key, value, _ := strings.Cut(entry, "=")
		if strings.HasPrefix(key, "COMPANY_") {
			if err := os.Unsetenv(key); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Setenv(key, value) })
		}
	}
	file, err := filepath.Abs("../../configs/config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := url.Parse(d.dsn)
	if err != nil {
		t.Fatal(err)
	}
	password, _ := parsed.User.Password()
	t.Setenv("COMPANY_CONFIG_FILE", file)
	t.Setenv("COMPANY_POSTGRES_CONNECTION_HOST", parsed.Hostname())
	t.Setenv("COMPANY_POSTGRES_CONNECTION_PORT", parsed.Port())
	t.Setenv("COMPANY_POSTGRES_CONNECTION_USER", parsed.User.Username())
	t.Setenv("COMPANY_POSTGRES_CONNECTION_PASSWORD", password)
	t.Setenv("COMPANY_POSTGRES_CONNECTION_DATABASE", strings.TrimPrefix(parsed.Path, "/"))
	t.Setenv("COMPANY_AUTHORIZATION_STORE_ID", "store")
	t.Setenv("COMPANY_AUTHORIZATION_AUTHORIZATION_MODEL_ID", "model")
	t.Setenv("COMPANY_TRACING_ENABLED", "false")
	t.Setenv("COMPANY_METRICS_ENABLED", "false")
	t.Setenv("COMPANY_SHUTDOWN_TIMEOUT", "1s")
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := grpc.NewServer()
	openfgav1.RegisterOpenFGAServiceServer(server, &bootOpenFGA{actor: d.actor})
	identitypb.RegisterIdentityDirectoryServiceServer(server, &bootDirectory{})
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	t.Cleanup(func() { server.Stop(); _ = listener.Close(); <-done })
	t.Setenv("COMPANY_AUTHORIZATION_CLIENT_TARGET", listener.Addr().String())
	t.Setenv("COMPANY_IDENTITY_CLIENT_TARGET", listener.Addr().String())
	t.Setenv("COMPANY_IDENTITY_TOKEN", "boot-directory-credential")
}

func freeBootAddress(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}

	return addr
}

func TestAppRun(t *testing.T) {
	for _, metricsEnabled := range []bool{false, true} {
		t.Run(fmt.Sprintf("metrics_%v", metricsEnabled), func(t *testing.T) {
			d := newDatabase(t)
			bootEnvironment(t, d)
			address := freeBootAddress(t)
			metricsAddress := freeBootAddress(t)
			t.Setenv("COMPANY_GRPC_SERVER_ADDR", address)
			t.Setenv("COMPANY_METRICS_ENABLED", fmt.Sprint(metricsEnabled))
			t.Setenv("COMPANY_METRICS_ADDR", metricsAddress)
			parent, cancel := context.WithCancel(t.Context())
			defer cancel()
			done := make(chan error, 1)
			go func() { done <- app.Run(parent) }()
			conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			ctx, stop := context.WithTimeout(t.Context(), 5*time.Second)
			defer stop()
			ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs("x-principal-sub", d.actor.String()))
			created, err := pb.NewCompanyServiceClient(conn).CreateCompany(
				ctx,
				&pb.CreateCompanyRequest{CreateRequestId: uuid.NewString(), Details: &pb.CompanyDetailsInput{Name: "Booted company"}},
				grpc.WaitForReady(true),
			)
			if err != nil {
				cancel()
				select {
				case runErr := <-done:
					t.Fatalf("RPC error %v, run error %v", err, runErr)
				case <-time.After(2 * time.Second):
					t.Fatal(err)
				}
			}
			if created.Owner.IdentityId != d.actor.String() || created.Company.Version != 1 {
				t.Fatal("DI returned incorrect creation result")
			}
			invited, err := pb.NewMembershipServiceClient(conn).InviteMember(
				ctx,
				&pb.InviteMemberRequest{
					CompanyId:              created.Company.Id,
					CreateRequestId:        uuid.NewString(),
					ExpectedCompanyVersion: 1,
					InviteeIdentityId:      uuid.NewString(),
					ProposedRole:           pb.MemberRole_MEMBER_ROLE_RECRUITER,
					ExpiresAt:              timestamppb.New(time.Now().Add(time.Hour)),
				},
			)
			if err != nil {
				t.Fatalf("invite through Identity directory: %v", err)
			}
			if invited.Invitation.Status != pb.InvitationStatus_INVITATION_STATUS_PENDING || invited.CompanyVersion != 2 {
				t.Fatal("DI did not create an invitation")
			}
			recipientContext := metadata.NewOutgoingContext(ctx, metadata.Pairs("x-principal-sub", invited.Invitation.InviteeIdentityId))
			accepted, err := pb.NewMembershipServiceClient(conn).AcceptInvitation(recipientContext, &pb.AcceptInvitationRequest{CompanyId: created.Company.Id, InvitationId: invited.Invitation.Id, ExpectedCompanyVersion: invited.CompanyVersion, ExpectedVersion: invited.Invitation.Version})
			if err != nil {
				t.Fatalf("accept invitation through DI: %v", err)
			}
			if accepted.Member.IdentityId != invited.Invitation.InviteeIdentityId || accepted.Member.Status != pb.MemberStatus_MEMBER_STATUS_ACTIVE {
				t.Fatal("DI did not activate invited membership")
			}

			if metricsEnabled {
				client := &http.Client{Timeout: time.Second}
				response, err := client.Get("http://" + metricsAddress + "/metrics")
				if err != nil {
					t.Fatal(err)
				}
				if response.StatusCode != http.StatusOK {
					t.Fatalf("metrics status=%d", response.StatusCode)
				}
				_ = response.Body.Close()
			}
			cancel()
			select {
			case err := <-done:
				if err != nil {
					t.Fatalf("shutdown error=%v", err)
				}
			case <-time.After(3 * time.Second):
				t.Fatal("company service did not stop")
			}
		})
	}
}

func TestAppRunBindFailure(t *testing.T) {
	for _, name := range []string{"occupied gRPC address stops application"} {
		t.Run(name, func(t *testing.T) {
			d := newDatabase(t)
			bootEnvironment(t, d)
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer listener.Close()
			t.Setenv("COMPANY_GRPC_SERVER_ADDR", listener.Addr().String())
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			if err := app.Run(ctx); err == nil || !strings.Contains(err.Error(), "listen grpc") {
				t.Fatalf("error=%v", err)
			}
		})
	}
}
