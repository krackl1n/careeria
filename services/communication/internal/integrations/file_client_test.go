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
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	domain "github.com/krackl1n/careeria/services/communication/internal/domain"
	"github.com/krackl1n/careeria/services/communication/internal/domain/attachment"
	"github.com/krackl1n/careeria/services/communication/internal/domain/reservation"
	fileadapter "github.com/krackl1n/careeria/services/communication/internal/integrations/file"
	"github.com/krackl1n/careeria/services/communication/internal/integrations/rpcclient"
)

type fileServer struct {
	pb.UnimplementedFileBindingServiceServer
	file       *pb.StoredFile
	binding    *pb.FileResourceBinding
	bindCalls  int
	abortFirst bool
	fail       codes.Code
	wrongScope bool
	unverified bool
}

func (s *fileServer) InspectFileForBinding(ctx context.Context, req *pb.InspectFileForBindingRequest) (*pb.InspectFileForBindingResponse, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	if len(md.Get("x-principal-sub")) != 1 || md.Get("x-principal-sub")[0] != "service-principal" {
		return nil, status.Error(codes.Unauthenticated, "missing principal")
	}
	if s.fail != codes.OK {
		return nil, status.Error(s.fail, "private File details")
	}
	return &pb.InspectFileForBindingResponse{File: s.file}, nil
}
func (s *fileServer) BindFile(_ context.Context, req *pb.BindFileRequest) (*pb.BindFileResponse, error) {
	s.bindCalls++
	if s.abortFirst && s.bindCalls == 1 {
		return nil, status.Error(codes.Aborted, "version changed")
	}
	if req.ExpectedFileVersion != s.file.Version || req.OperationId != s.binding.BindOperationId {
		return nil, status.Error(codes.InvalidArgument, "bad operation attributes")
	}
	if s.wrongScope {
		s.binding.ResourceId = uuid.NewString()
	}
	return &pb.BindFileResponse{Binding: s.binding, FileVersion: s.file.Version + 1}, nil
}
func (s *fileServer) GetFileBinding(context.Context, *pb.GetFileBindingRequest) (*pb.GetFileBindingResponse, error) {
	return &pb.GetFileBindingResponse{File: s.file, Binding: s.binding}, nil
}
func (s *fileServer) ReleaseBinding(_ context.Context, req *pb.ReleaseBindingRequest) (*pb.ReleaseBindingResponse, error) {
	if req.ExpectedFileVersion != s.file.Version || req.ExpectedBindingVersion != s.binding.Version {
		return nil, status.Error(codes.Aborted, "bad versions")
	}
	s.binding.Status = pb.FileBindingStatus_FILE_BINDING_STATUS_RELEASED
	s.binding.ReleaseOperationId = &req.OperationId
	return &pb.ReleaseBindingResponse{Binding: s.binding, FileVersion: s.file.Version + 1}, nil
}
func (s *fileServer) ResolveBindingRelease(_ context.Context, req *pb.ResolveBindingReleaseRequest) (*pb.ResolveBindingReleaseResponse, error) {
	s.binding.Status = pb.FileBindingStatus_FILE_BINDING_STATUS_RELEASED
	s.binding.ReleaseOperationId = &req.ReleaseOperationId
	if s.unverified {
		s.file.Verified = nil
	}
	return &pb.ResolveBindingReleaseResponse{File: s.file, Binding: s.binding}, nil
}
func (s *fileServer) GetDownloadURL(context.Context, *pb.GetDownloadURLRequest) (*pb.GetDownloadURLResponse, error) {
	return &pb.GetDownloadURLResponse{Url: "https://storage.example/file", ExpiresAt: timestamppb.New(time.Now().Add(time.Minute))}, nil
}

func fileClient(t *testing.T, s *fileServer) (*fileadapter.Client, reservation.Reservation, uuid.UUID) {
	t.Helper()
	messageID := uuid.New()
	r, err := reservation.New(uuid.New(), uuid.New(), uuid.New(), uuid.New())
	if err != nil {
		t.Fatal(err)
	}
	s.file = &pb.StoredFile{Id: r.FileID.String(), OwnerIdentityId: uuid.NewString(), Purpose: "message_attachment", State: pb.FileState_FILE_STATE_READY, DeclaredFilename: "file.pdf", Verified: &pb.VerifiedFileContent{MimeType: "application/pdf", SizeBytes: 42}, Version: 7}
	s.binding = &pb.FileResourceBinding{Id: uuid.NewString(), FileId: r.FileID.String(), OwnerService: "communication", ResourceType: "message", ResourceId: messageID.String(), BindOperationId: r.BindOperationID.String(), Status: pb.FileBindingStatus_FILE_BINDING_STATUS_ACTIVE, Version: 2, CreatedAt: timestamppb.Now()}
	listener := bufconn.Listen(1 << 20)
	server := grpc.NewServer()
	pb.RegisterFileBindingServiceServer(server, s)
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	t.Cleanup(func() { server.Stop(); _ = listener.Close(); <-done })
	conn, err := grpc.NewClient("passthrough:///file", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }), grpc.WithChainUnaryInterceptor(rpcclient.Interceptors(time.Second, metadata.Pairs("x-principal-sub", "service-principal"))...))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	client, err := fileadapter.NewClient(pb.NewFileBindingServiceClient(conn), 3)
	if err != nil {
		t.Fatal(err)
	}
	return client, r, messageID
}

func TestFileBind(t *testing.T) {
	for _, tc := range []struct {
		name  string
		abort bool
		scope bool
		fail  codes.Code
		want  error
	}{{name: "confirmed binding"}, {name: "CAS conflict reloads version", abort: true}, {name: "scope mismatch", scope: true}, {name: "dependency rejected", fail: codes.PermissionDenied, want: domain.ErrForbidden}, {name: "file not ready", fail: codes.FailedPrecondition, want: domain.ErrState}} {
		t.Run(tc.name, func(t *testing.T) {
			server := &fileServer{abortFirst: tc.abort, wrongScope: tc.scope, fail: tc.fail}
			client, r, messageID := fileClient(t, server)
			proof, err := client.Bind(t.Context(), uuid.New(), uuid.New(), messageID, r)
			if tc.scope {
				if err == nil {
					t.Fatal("wrong binding scope accepted")
				}
				return
			}
			if tc.want != nil {
				if !errors.Is(err, tc.want) {
					t.Fatalf("want %v, got %v", tc.want, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !proof.Ready || proof.Attachment.BindingID.String() != server.binding.Id {
				t.Fatal("wrong binding receipt")
			}
			if tc.abort && server.bindCalls != 2 {
				t.Fatal("CAS conflict was not retried")
			}
		})
	}
}
func TestFileReleaseReserved(t *testing.T) {
	for _, tc := range []struct {
		name       string
		unverified bool
	}{{"lost bind reply", false}, {"unverified cancellation", true}} {
		t.Run(tc.name, func(t *testing.T) {
			server := &fileServer{unverified: tc.unverified}
			client, r, messageID := fileClient(t, server)
			proof, err := client.ReleaseReserved(t.Context(), uuid.New(), uuid.New(), messageID, r)
			if err != nil {
				t.Fatal(err)
			}
			if tc.unverified {
				if proof != nil {
					t.Fatal("unverified cancellation manufactured attachment metadata")
				}
				return
			}
			if proof == nil || proof.FileID != r.FileID || server.binding.GetReleaseOperationId() != r.ReleaseOperationID.String() {
				t.Fatal("wrong release receipt")
			}
		})
	}
}
func TestFileRelease(t *testing.T) {
	for _, name := range []string{"versions loaded and stable release operation"} {
		t.Run(name, func(t *testing.T) {
			server := &fileServer{}
			client, r, _ := fileClient(t, server)
			bindingID := uuid.MustParse(server.binding.Id)
			if err := client.Release(t.Context(), r.FileID, bindingID, r.ReleaseOperationID); err != nil {
				t.Fatal(err)
			}
			if server.binding.GetReleaseOperationId() != r.ReleaseOperationID.String() {
				t.Fatal("release operation changed")
			}
		})
	}
}
func TestFileDownload(t *testing.T) {
	for _, tc := range []struct {
		name         string
		wrongMessage bool
	}{{"scoped grant", false}, {"different message", true}} {
		t.Run(tc.name, func(t *testing.T) {
			server := &fileServer{}
			client, r, messageID := fileClient(t, server)
			a, err := attachment.New(r.AttachmentID, messageID, r.FileID, uuid.MustParse(server.binding.Id), r.BindOperationID, r.ReleaseOperationID, "file.pdf", "application/pdf", 42, time.Now())
			if err != nil {
				t.Fatal(err)
			}
			target := messageID
			if tc.wrongMessage {
				target = uuid.New()
			}
			grant, err := client.Download(t.Context(), uuid.New(), uuid.New(), target, a)
			if tc.wrongMessage {
				if err == nil {
					t.Fatal("wrong scope accepted")
				}
				return
			}
			if err != nil || grant.URL == "" {
				t.Fatalf("download: %v", err)
			}
		})
	}
}
