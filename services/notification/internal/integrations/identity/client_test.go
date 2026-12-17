package identity

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/identity/admin/v1"
	grpcclient "github.com/krackl1n/careeria/grpc/client"
	domain "github.com/krackl1n/careeria/services/notification/internal/domain"
)

type recipientServer struct {
	pb.UnimplementedIdentityRecipientServiceServer
	id           uuid.UUID
	code         codes.Code
	differentID  bool
	invalidEmail bool
	wait         bool
}

func (s *recipientServer) GetRecipientEmail(ctx context.Context, request *pb.GetRecipientEmailRequest) (*pb.GetRecipientEmailResponse, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	values := md.Get("authorization")
	if len(values) != 1 || values[0] != "Bearer service-secret" {
		return nil, status.Error(codes.Unauthenticated, "wrong credentials")
	}
	if request.IdentityId != s.id.String() {
		return nil, status.Error(codes.InvalidArgument, "wrong recipient")
	}
	if s.wait {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	if s.code != codes.OK {
		return nil, status.Error(s.code, "private upstream details")
	}
	id := s.id
	if s.differentID {
		id = uuid.New()
	}
	email := "recipient@example.com"
	if s.invalidEmail {
		email = "invalid"
	}
	return &pb.GetRecipientEmailResponse{IdentityId: id.String(), Email: email}, nil
}

func TestClientGetEmail(t *testing.T) {
	for _, tt := range []struct {
		name         string
		code         codes.Code
		differentID  bool
		invalidEmail bool
		timeout      bool
		want         error
	}{
		{name: "email"}, {name: "missing", code: codes.NotFound, want: domain.ErrNotFound}, {name: "unverified", code: codes.FailedPrecondition, want: domain.ErrEmailUnavailable}, {name: "unavailable", code: codes.Unavailable, want: ErrUnavailable}, {name: "credentials rejected", code: codes.Unauthenticated, want: ErrUnavailable}, {name: "identity mismatch", differentID: true, want: ErrInvalidResponse}, {name: "invalid response", invalidEmail: true, want: ErrInvalidResponse}, {name: "deadline", timeout: true, want: context.DeadlineExceeded},
	} {
		t.Run(tt.name, func(t *testing.T) {
			id := uuid.New()
			upstream := &recipientServer{id: id, code: tt.code, differentID: tt.differentID, invalidEmail: tt.invalidEmail, wait: tt.timeout}
			server := grpc.NewServer()
			pb.RegisterIdentityRecipientServiceServer(server, upstream)
			listener := bufconn.Listen(1 << 20)
			done := make(chan error, 1)
			go func() { done <- server.Serve(listener) }()
			defer func() { server.Stop(); _ = listener.Close(); <-done }()
			timeout := time.Second
			if tt.timeout {
				timeout = 20 * time.Millisecond
			}
			chain, err := ClientInterceptors(Config{Enabled: true, Timeout: timeout, ServiceToken: "service-secret"})
			if err != nil {
				t.Fatal(err)
			}
			connection, err := grpcclient.New(
				grpcclient.Config{Target: "passthrough:///identity", Insecure: true},
				grpc.WithChainUnaryInterceptor(chain...),
				grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }),
			)
			if err != nil {
				t.Fatal(err)
			}
			defer connection.Close()
			adapter, err := NewClient(connection)
			if err != nil {
				t.Fatal(err)
			}
			ctx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("authorization", "Bearer end-user-token"))
			email, err := adapter.GetEmail(ctx, id)
			if !errors.Is(err, tt.want) {
				t.Fatalf("want %v, got %v", tt.want, err)
			}
			if err == nil && (email.IdentityID != id || email.Address != "recipient@example.com") {
				t.Fatal("wrong email")
			}
			if err != nil {
				if status.Code(err) != codes.Unknown {
					t.Fatal("gRPC status leaked out of adapter")
				}
				if strings.Contains(err.Error(), "private upstream details") {
					t.Fatal("upstream message leaked")
				}
			}
		})
	}
}
