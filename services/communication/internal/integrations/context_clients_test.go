package integrations_test

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	hiringpb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	identitypb "github.com/krackl1n/careeria/contracts/gen/careeria/identity/admin/v1"
	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	"github.com/krackl1n/careeria/services/communication/internal/domain/access"
	"github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
	hiringadapter "github.com/krackl1n/careeria/services/communication/internal/integrations/hiring"
	identityadapter "github.com/krackl1n/careeria/services/communication/internal/integrations/identity"
	"github.com/krackl1n/careeria/services/communication/internal/integrations/rpcclient"
)

type contextServer struct {
	identitypb.UnimplementedIdentityDirectoryServiceServer
	hiringpb.UnimplementedApplicationServiceServer
	hiringpb.UnimplementedInterviewServiceServer
	allowed               map[string]bool
	interviewParticipants []*hiringpb.InterviewParticipant
	mismatch              bool
}

func (s *contextServer) RequireActiveIdentities(ctx context.Context, req *identitypb.RequireActiveIdentitiesRequest) (*identitypb.RequireActiveIdentitiesResponse, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	if len(md.Get("authorization")) != 1 || md.Get("authorization")[0] != "Bearer test-token" {
		return nil, status.Error(codes.Unauthenticated, "wrong credentials")
	}
	for _, id := range req.IdentityIds {
		if !s.allowed[id] {
			return nil, status.Error(codes.NotFound, "not active")
		}
	}
	return &identitypb.RequireActiveIdentitiesResponse{}, nil
}
func (s *contextServer) GetApplication(ctx context.Context, req *hiringpb.GetApplicationRequest) (*hiringpb.GetApplicationResponse, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	if len(md.Get("x-principal-sub")) != 1 || !s.allowed[md.Get("x-principal-sub")[0]] {
		return nil, status.Error(codes.PermissionDenied, "cannot read application")
	}
	id := req.ApplicationId
	if s.mismatch {
		id = uuid.NewString()
	}
	return &hiringpb.GetApplicationResponse{Application: &hiringpb.Application{Id: id}}, nil
}
func (s *contextServer) GetInterview(ctx context.Context, req *hiringpb.GetInterviewRequest) (*hiringpb.GetInterviewResponse, error) {
	return &hiringpb.GetInterviewResponse{Interview: &hiringpb.Interview{Id: req.InterviewId, Participants: s.interviewParticipants}}, nil
}
func contextConnection(t *testing.T, server *contextServer) *grpc.ClientConn {
	t.Helper()
	listener := bufconn.Listen(1 << 20)
	rpc := grpc.NewServer()
	identitypb.RegisterIdentityDirectoryServiceServer(rpc, server)
	hiringpb.RegisterApplicationServiceServer(rpc, server)
	hiringpb.RegisterInterviewServiceServer(rpc, server)
	done := make(chan error, 1)
	go func() { done <- rpc.Serve(listener) }()
	t.Cleanup(func() { rpc.Stop(); _ = listener.Close(); <-done })
	conn, err := grpc.NewClient("passthrough:///contexts", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }), grpc.WithChainUnaryInterceptor(rpcclient.Interceptors(time.Second, metadata.Pairs("authorization", "Bearer test-token"))...))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}
func TestIdentityRequireActive(t *testing.T) {
	for _, tc := range []struct {
		name    string
		missing bool
	}{{"all active", false}, {"inactive identity", true}} {
		t.Run(tc.name, func(t *testing.T) {
			actor, peer := uuid.New(), uuid.New()
			allowed := map[string]bool{actor.String(): true, peer.String(): !tc.missing}
			server := &contextServer{allowed: allowed}
			conn := contextConnection(t, server)
			directory, err := identityadapter.NewDirectory(identitypb.NewIdentityDirectoryServiceClient(conn))
			if err != nil {
				t.Fatal(err)
			}
			err = directory.RequireActive(t.Context(), []uuid.UUID{actor, peer})
			if tc.missing {
				if !errors.Is(err, domain.ErrNotFound) {
					t.Fatalf("inactive identity: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
func TestHiringCheckParticipants(t *testing.T) {
	for _, tc := range []struct {
		name     string
		kind     conversation.Type
		missing  bool
		mismatch bool
		want     error
	}{{name: "application access for every participant", kind: conversation.Application}, {name: "unauthorized application participant", kind: conversation.Application, missing: true, want: domain.ErrForbidden}, {name: "wrong context response", kind: conversation.Application, mismatch: true}, {name: "interview participant set", kind: conversation.Interview}, {name: "outsider to interview", kind: conversation.Interview, missing: true, want: domain.ErrForbidden}} {
		t.Run(tc.name, func(t *testing.T) {
			actor, peer := uuid.New(), uuid.New()
			server := &contextServer{allowed: map[string]bool{actor.String(): true, peer.String(): !tc.missing}, mismatch: tc.mismatch, interviewParticipants: []*hiringpb.InterviewParticipant{{IdentityId: actor.String()}}}
			if !tc.missing {
				server.interviewParticipants = append(server.interviewParticipants, &hiringpb.InterviewParticipant{IdentityId: peer.String()})
			}
			conn := contextConnection(t, server)
			authority, err := hiringadapter.NewContextAuthority(hiringpb.NewApplicationServiceClient(conn), hiringpb.NewInterviewServiceClient(conn))
			if err != nil {
				t.Fatal(err)
			}
			err = authority.CheckParticipants(t.Context(), actor, access.Resource{Type: tc.kind, ContextID: uuid.New()}, []uuid.UUID{actor, peer})
			if tc.mismatch {
				if err == nil {
					t.Fatal("wrong context accepted")
				}
				return
			}
			if !errors.Is(err, tc.want) {
				t.Fatalf("check participants: %v", err)
			}
		})
	}
}
