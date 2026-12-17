package grpc

import (
	"context"
	"io"
	"log/slog"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/ctxmeta"
	"github.com/krackl1n/careeria/grpc/interceptor"
	grpcserver "github.com/krackl1n/careeria/grpc/server"
	"github.com/krackl1n/careeria/services/file/internal/domain/access"
	"github.com/krackl1n/careeria/services/file/internal/domain/binding"
	"github.com/krackl1n/careeria/services/file/internal/domain/content"
	"github.com/krackl1n/careeria/services/file/internal/domain/file"
	"github.com/krackl1n/careeria/services/file/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/file/internal/domain/storage"
	"github.com/krackl1n/careeria/services/file/internal/domain/uploadsession"
	bindinghandler "github.com/krackl1n/careeria/services/file/internal/transport/grpc/filebinding"
	"github.com/krackl1n/careeria/services/file/internal/transport/grpc/fileretention"
	uploadhandler "github.com/krackl1n/careeria/services/file/internal/transport/grpc/fileupload"
	"github.com/krackl1n/careeria/services/file/internal/transport/grpc/principal"
)

type invocation struct {
	Method        string
	Caller        access.Caller
	Attributes    []any
	RequestID     string
	CorrelationID string
}

type businessStub struct {
	calls       chan invocation
	upload      readmodel.Upload
	signed      storage.SignedURL
	first       *storage.SignedURL
	fileVersion int64
	resultError error
	handle      func(context.Context) error
}

func (s *businessStub) record(ctx context.Context, method string, caller access.Caller, attributes ...any) error {
	requestID, _ := ctxmeta.RequestID(ctx)
	correlationID, _ := ctxmeta.CorrelationID(ctx)
	s.calls <- invocation{Method: method, Caller: caller, Attributes: attributes, RequestID: requestID, CorrelationID: correlationID}
	if s.handle != nil {
		return s.handle(ctx)
	}
	return s.resultError
}

func (s *businessStub) BeginUpload(
	ctx context.Context,
	caller access.Caller,
	operationID uuid.UUID,
	ownerID uuid.UUID,
	purpose string,
	filename string,
	resourceType string,
	resourceID uuid.UUID,
	declared content.Declaration,
) (readmodel.Upload, *storage.SignedURL, error) {
	if err := s.record(ctx, "BeginUpload", caller, operationID, ownerID, purpose, filename, resourceType, resourceID, declared); err != nil {
		return readmodel.Upload{}, nil, err
	}
	return s.upload, s.first, nil
}

func (s *businessStub) GetUpload(ctx context.Context, caller access.Caller, sessionID uuid.UUID) (readmodel.Upload, error) {
	if err := s.record(ctx, "GetUpload", caller, sessionID); err != nil {
		return readmodel.Upload{}, err
	}
	return s.upload, nil
}

func (s *businessStub) GetUploadOperation(ctx context.Context, caller access.Caller, operationID uuid.UUID) (readmodel.Upload, error) {
	if err := s.record(ctx, "GetUploadOperation", caller, operationID); err != nil {
		return readmodel.Upload{}, err
	}
	return s.upload, nil
}

func (s *businessStub) RenewUploadURL(ctx context.Context, caller access.Caller, sessionID uuid.UUID, partNumber int32, expectedSession int64, expectedFile int64) (readmodel.Upload, storage.SignedURL, error) {
	if err := s.record(ctx, "RenewUploadURL", caller, sessionID, partNumber, expectedSession, expectedFile); err != nil {
		return readmodel.Upload{}, storage.SignedURL{}, err
	}
	return s.upload, s.signed, nil
}

func (s *businessStub) CompleteUpload(ctx context.Context, caller access.Caller, sessionID uuid.UUID, expectedSession int64, expectedFile int64) (readmodel.Upload, error) {
	if err := s.record(ctx, "CompleteUpload", caller, sessionID, expectedSession, expectedFile); err != nil {
		return readmodel.Upload{}, err
	}
	return s.upload, nil
}

func (s *businessStub) CancelUpload(ctx context.Context, caller access.Caller, sessionID uuid.UUID, expectedSession int64, expectedFile int64) (readmodel.Upload, error) {
	if err := s.record(ctx, "CancelUpload", caller, sessionID, expectedSession, expectedFile); err != nil {
		return readmodel.Upload{}, err
	}
	return s.upload, nil
}

func (s *businessStub) GetFileStatus(ctx context.Context, caller access.Caller, fileID uuid.UUID, bindingID uuid.UUID) (*file.File, error) {
	if err := s.record(ctx, "GetFileStatus", caller, fileID, bindingID); err != nil {
		return nil, err
	}
	return s.upload.File, nil
}

func (s *businessStub) BindFile(
	ctx context.Context,
	caller access.Caller,
	fileID uuid.UUID,
	operationID uuid.UUID,
	expectedFile int64,
	resourceType string,
	resourceID uuid.UUID,
) (*binding.Binding, int64, error) {
	if err := s.record(ctx, "BindFile", caller, fileID, operationID, expectedFile, resourceType, resourceID); err != nil {
		return nil, 0, err
	}
	return s.upload.Binding, s.fileVersion, nil
}

func (s *businessStub) ReleaseBinding(
	ctx context.Context,
	caller access.Caller,
	fileID uuid.UUID,
	bindingID uuid.UUID,
	operationID uuid.UUID,
	expectedFile int64,
	expectedBinding int64,
) (*binding.Binding, int64, error) {
	if err := s.record(ctx, "ReleaseBinding", caller, fileID, bindingID, operationID, expectedFile, expectedBinding); err != nil {
		return nil, 0, err
	}
	return s.upload.Binding, s.fileVersion, nil
}

func (s *businessStub) GetDownloadURL(ctx context.Context, caller access.Caller, fileID uuid.UUID, bindingID uuid.UUID) (storage.SignedURL, error) {
	if err := s.record(ctx, "GetDownloadURL", caller, fileID, bindingID); err != nil {
		return storage.SignedURL{}, err
	}
	return s.signed, nil
}

type rpcFixture struct {
	stub        *businessStub
	actor       uuid.UUID
	operationID uuid.UUID
	ownerID     uuid.UUID
	resourceID  uuid.UUID
	now         time.Time
	server      *grpcserver.Server
	conn        *grpc.ClientConn
	registry    *prometheus.Registry
	file        *pb.StoredFile
	session     *pb.FileUploadSession
	binding     *pb.FileResourceBinding
	observation *pb.FileUploadObservation
	part        *pb.FileUploadPartURL
}

func newRPCFixture(t *testing.T, modify func(*businessStub), timeouts *interceptor.MethodTimeoutConfig) *rpcFixture {
	t.Helper()
	now := time.Now().UTC().Truncate(time.Microsecond)
	actor := uuid.New()
	f := &file.File{
		ID:               uuid.New(),
		OwnerIdentityID:  uuid.New(),
		Purpose:          "resume",
		State:            file.Ready,
		DeclaredFilename: "resume.pdf",
		Declared:         content.Declaration{MIMEType: "private-declaration"},
		StorageObjectKey: "private-object-key",
		StorageVersionID: "private-object-version",
		Verified:         &content.Metadata{MIMEType: "application/pdf", SizeBytes: 42, SHA256: strings.Repeat("a", 64)},
		Version:          7,
		CreatedAt:        now,
		UpdatedAt:        now,
		ReadyAt:          now,
	}
	b := &binding.Binding{
		ID:              uuid.New(),
		FileID:          f.ID,
		OwnerService:    "candidate",
		ResourceType:    "resume_version",
		ResourceID:      uuid.New(),
		BindOperationID: uuid.New(),
		Status:          binding.Active,
		Version:         5,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	session := &uploadsession.Session{
		ID:                     uuid.New(),
		FileID:                 f.ID,
		InitialBindingID:       b.ID,
		CallerService:          "candidate",
		BeginOperationID:       uuid.New(),
		RequestHash:            "private-request-hash",
		State:                  uploadsession.Completed,
		MultipartUploadID:      "private-multipart-id",
		ExpiresAt:              now.Add(time.Hour),
		LastUploadURLExpiresAt: now.Add(time.Minute),
		Version:                9,
		CreatedAt:              now,
		UpdatedAt:              now,
	}
	signed := storage.SignedURL{URL: "https://objects.example/presigned", ExpiresAt: now.Add(time.Minute)}
	stub := &businessStub{
		calls:       make(chan invocation, 50),
		upload:      readmodel.Upload{File: f, Session: session, Binding: b},
		signed:      signed,
		first:       &signed,
		fileVersion: 11,
	}
	result := &rpcFixture{stub: stub, actor: actor, operationID: uuid.New(), ownerID: uuid.New(), resourceID: uuid.New(), now: now}
	result.file = &pb.StoredFile{
		Id:               f.ID.String(),
		OwnerIdentityId:  f.OwnerIdentityID.String(),
		Purpose:          "resume",
		State:            pb.FileState_FILE_STATE_READY,
		DeclaredFilename: "resume.pdf",
		Verified:         &pb.VerifiedFileContent{MimeType: "application/pdf", SizeBytes: 42, Sha256: strings.Repeat("a", 64)},
		Version:          7,
		CreatedAt:        timestamppb.New(now),
		UpdatedAt:        timestamppb.New(now),
		ReadyAt:          timestamppb.New(now),
	}
	result.binding = &pb.FileResourceBinding{
		Id:              b.ID.String(),
		FileId:          f.ID.String(),
		OwnerService:    "candidate",
		ResourceType:    "resume_version",
		ResourceId:      b.ResourceID.String(),
		BindOperationId: b.BindOperationID.String(),
		Status:          pb.FileBindingStatus_FILE_BINDING_STATUS_ACTIVE,
		Version:         5,
		CreatedAt:       timestamppb.New(now),
	}
	result.session = &pb.FileUploadSession{
		Id:                     session.ID.String(),
		FileId:                 f.ID.String(),
		BeginOperationId:       session.BeginOperationID.String(),
		State:                  pb.FileUploadState_FILE_UPLOAD_STATE_COMPLETED,
		ExpiresAt:              timestamppb.New(session.ExpiresAt),
		LastUploadUrlExpiresAt: timestamppb.New(session.LastUploadURLExpiresAt),
		Version:                9,
		CreatedAt:              timestamppb.New(now),
		UpdatedAt:              timestamppb.New(now),
	}
	result.observation = &pb.FileUploadObservation{File: result.file, Session: result.session, Binding: result.binding}
	result.part = &pb.FileUploadPartURL{PartNumber: 1, Url: signed.URL, Method: "PUT", ExpiresAt: timestamppb.New(signed.ExpiresAt)}
	if modify != nil {
		modify(stub)
	}
	callers, err := principal.NewResolver(map[string]uuid.UUID{"candidate": actor})
	if err != nil {
		t.Fatal(err)
	}
	uploads, err := uploadhandler.NewHandler(stub, callers)
	if err != nil {
		t.Fatal(err)
	}
	bindings, err := bindinghandler.NewHandler(stub, callers)
	if err != nil {
		t.Fatal(err)
	}
	retention, err := fileretention.NewHandler(stub, callers)
	if err != nil {
		t.Fatal(err)
	}
	registry := prometheus.NewRegistry()
	metrics, err := interceptor.NewMetrics(interceptor.MetricsConfig{Namespace: "file_test", Subsystem: "grpc"}, registry)
	if err != nil {
		t.Fatal(err)
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	server, err := NewServer(grpcserver.Config{Addr: "127.0.0.1:0"}, logger, metrics, uploads, bindings, retention, timeouts)
	if err != nil {
		t.Fatal(err)
	}
	listener := bufconn.Listen(1024 * 1024)
	done := make(chan error, 1)
	go func() { done <- server.GRPC().Serve(listener) }()
	t.Cleanup(func() { server.GRPC().Stop(); _ = listener.Close(); <-done })
	conn, err := grpc.NewClient(
		"passthrough:///file",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	result.conn = conn
	result.server = server
	result.registry = registry
	return result
}

func (s *businessStub) InspectFileForBinding(ctx context.Context, caller access.Caller, fileID uuid.UUID, resourceType string, resourceID uuid.UUID) (*file.File, error) {
	return s.upload.File, s.record(ctx, "InspectFileForBinding", caller, fileID, resourceType, resourceID)
}
func (s *businessStub) GetFileBinding(ctx context.Context, caller access.Caller, fileID, bindingID uuid.UUID) (*file.File, *binding.Binding, error) {
	return s.upload.File, s.upload.Binding, s.record(ctx, "GetFileBinding", caller, fileID, bindingID)
}
func (s *businessStub) ResolveBindingRelease(ctx context.Context, caller access.Caller, fileID, bindID, releaseID uuid.UUID, resourceType string, resourceID uuid.UUID) (*file.File, *binding.Binding, error) {
	return s.upload.File, s.upload.Binding, s.record(ctx, "ResolveBindingRelease", caller, fileID, bindID, releaseID, resourceType, resourceID)
}

func (s *businessStub) ResolveRetainedFiles(ctx context.Context, caller access.Caller, kind string, resourceID uuid.UUID, purpose string, ids []uuid.UUID) ([]readmodel.RetainedFile, error) {
	return []readmodel.RetainedFile{{FileID: ids[0], BindingID: s.upload.Binding.ID}}, s.record(ctx, "ResolveRetainedFiles", caller, kind, resourceID, purpose, ids)
}
