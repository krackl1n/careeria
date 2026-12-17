package identity

import (
	"context"
	"net"
	"sync/atomic"
	"testing"
	"time"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/identity/admin/v1"
	"github.com/krackl1n/careeria/ctxmeta"
	grpcclient "github.com/krackl1n/careeria/grpc/client"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

type directoryTestServer struct {
	pb.UnimplementedIdentityDirectoryServiceServer
	block    bool
	calls    atomic.Int32
	received chan metadata.MD
}

func (s *directoryTestServer) RequireActiveIdentities(ctx context.Context, _ *pb.RequireActiveIdentitiesRequest) (*pb.RequireActiveIdentitiesResponse, error) {
	s.calls.Add(1)
	md, _ := metadata.FromIncomingContext(ctx)
	s.received <- md
	if s.block {
		<-ctx.Done()
		return nil, status.FromContextError(ctx.Err()).Err()
	}
	return &pb.RequireActiveIdentitiesResponse{}, nil
}
func TestNewConnectionInterceptors(t *testing.T) {
	for _, test := range []struct {
		name  string
		id    string
		block bool
		code  codes.Code
	}{
		{name: "service credential and request ID", id: "56fb26ab-05fb-45e9-907b-e03c63f7431e"},
		{name: "invalid request rejected before RPC", id: "invalid", code: codes.InvalidArgument},
		{name: "RPC deadline", id: "56fb26ab-05fb-45e9-907b-e03c63f7431e", block: true, code: codes.DeadlineExceeded},
	} {
		t.Run(test.name, func(t *testing.T) {
			listener := bufconn.Listen(1 << 20)
			t.Cleanup(func() { _ = listener.Close() })
			server := grpc.NewServer()
			t.Cleanup(server.Stop)
			handler := &directoryTestServer{block: test.block, received: make(chan metadata.MD, 1)}
			pb.RegisterIdentityDirectoryServiceServer(server, handler)
			go func() { _ = server.Serve(listener) }()
			timeout := time.Second
			if test.block {
				timeout = 100 * time.Millisecond
			}
			connection, err := NewConnection(grpcclient.Config{Target: "passthrough:///identity-directory", Insecure: true}, timeout, "directory-secret", grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }))
			require.NoError(t, err)
			t.Cleanup(func() { _ = connection.Close() })
			ctx := ctxmeta.WithRequestID(t.Context(), "directory-test-request")
			ctx = metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer external-user-token")
			_, err = pb.NewIdentityDirectoryServiceClient(connection).RequireActiveIdentities(ctx, &pb.RequireActiveIdentitiesRequest{IdentityIds: []string{test.id}})
			require.Equal(t, test.code, status.Code(err))
			if test.code == codes.InvalidArgument {
				require.Zero(t, handler.calls.Load())
				return
			}
			select {
			case md := <-handler.received:
				require.Equal(t, []string{"Bearer directory-secret"}, md.Get("authorization"))
				require.Equal(t, []string{"directory-test-request"}, md.Get("x-request-id"))
			case <-time.After(time.Second):
				t.Fatal("directory RPC was not received")
			}
		})
	}
}
func TestNewConnectionConfiguration(t *testing.T) {
	for _, test := range []struct {
		name    string
		timeout time.Duration
		token   string
		target  string
	}{
		{name: "missing timeout", token: "secret", target: "identity:50052"},
		{name: "missing credential", timeout: time.Second, target: "identity:50052"},
		{name: "invalid credential", timeout: time.Second, token: "invalid token", target: "identity:50052"},
		{name: "missing target", timeout: time.Second, token: "secret"},
	} {
		t.Run(test.name, func(t *testing.T) {
			connection, err := NewConnection(grpcclient.Config{Target: test.target, Insecure: true}, test.timeout, test.token)
			require.Error(t, err)
			require.Nil(t, connection)
		})
	}
}
