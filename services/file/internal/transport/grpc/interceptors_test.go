package grpc

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/grpc/interceptor"
	"github.com/krackl1n/careeria/services/file/internal/usecase/apperr"
)

func TestRPCPrincipal(t *testing.T) {
	for _, tc := range []struct {
		name   string
		values []string
		known  bool
		spoof  string
		want   codes.Code
	}{
		{name: "missing principal", want: codes.Unauthenticated},
		{name: "malformed principal", values: []string{"invalid"}, want: codes.Unauthenticated},
		{name: "nil UUID", values: []string{uuid.Nil.String()}, want: codes.Unauthenticated},
		{name: "duplicate identities", values: []string{uuid.NewString(), uuid.NewString()}, want: codes.Unauthenticated},
		{name: "unknown service identity", values: []string{uuid.NewString()}, want: codes.PermissionDenied},
		{name: "forged service name", values: []string{uuid.NewString()}, spoof: "candidate", want: codes.PermissionDenied},
		{name: "configured identity", known: true, want: codes.OK},
		{name: "service name comes from principal", known: true, spoof: "hiring", want: codes.OK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newRPCFixture(t, nil, nil)
			values := tc.values
			if tc.known {
				values = []string{f.actor.String()}
			}
			md := metadata.MD{"x-principal-sub": values}
			if tc.spoof != "" {
				md.Set("x-caller-service", tc.spoof)
				md.Set("x-principal-service", tc.spoof)
			}
			ctx := metadata.NewOutgoingContext(t.Context(), md)
			_, err := pb.NewFileUploadServiceClient(f.conn).GetUpload(ctx, &pb.GetUploadRequest{UploadSessionId: f.session.Id})
			if status.Code(err) != tc.want {
				t.Fatalf("error = %v, want %s", err, tc.want)
			}
			if tc.want == codes.OK {
				call := <-f.stub.calls
				if call.Caller.Service != "candidate" || call.Caller.IdentityID != f.actor {
					t.Fatalf("caller = %#v", call.Caller)
				}
			} else if len(f.stub.calls) != 0 {
				t.Fatal("untrusted caller reached service")
			}
		})
	}
}

func TestRPCValidation(t *testing.T) {
	id := uuid.NewString()
	for _, tc := range []struct {
		name     string
		method   string
		request  proto.Message
		response proto.Message
	}{
		{
			"begin UUID",
			pb.FileUploadService_BeginUpload_FullMethodName,
			&pb.BeginUploadRequest{
				OperationId:      "invalid",
				OwnerIdentityId:  id,
				Purpose:          "resume",
				DeclaredFilename: "resume.pdf",
				ResourceType:     "resume_version",
				ResourceId:       id,
			},
			&pb.BeginUploadResponse{},
		},
		{
			"begin filename",
			pb.FileUploadService_BeginUpload_FullMethodName,
			&pb.BeginUploadRequest{
				OperationId:      id,
				OwnerIdentityId:  id,
				Purpose:          "resume",
				DeclaredFilename: "a\r\n.pdf",
				ResourceType:     "resume_version",
				ResourceId:       id,
			},
			&pb.BeginUploadResponse{},
		},
		{
			"get upload UUID",
			pb.FileUploadService_GetUpload_FullMethodName,
			&pb.GetUploadRequest{UploadSessionId: "invalid"},
			&pb.GetUploadResponse{},
		},
		{
			"get operation UUID",
			pb.FileUploadService_GetUploadOperation_FullMethodName,
			&pb.GetUploadOperationRequest{OperationId: "invalid"},
			&pb.GetUploadOperationResponse{},
		},
		{
			"renew part",
			pb.FileUploadService_RenewUploadURL_FullMethodName,
			&pb.RenewUploadURLRequest{UploadSessionId: id, PartNumber: 0, ExpectedSessionVersion: 1, ExpectedFileVersion: 1},
			&pb.RenewUploadURLResponse{},
		},
		{
			"complete CAS",
			pb.FileUploadService_CompleteUpload_FullMethodName,
			&pb.CompleteUploadRequest{UploadSessionId: id, ExpectedSessionVersion: 0, ExpectedFileVersion: 1},
			&pb.CompleteUploadResponse{},
		},
		{
			"cancel CAS",
			pb.FileUploadService_CancelUpload_FullMethodName,
			&pb.CancelUploadRequest{UploadSessionId: id, ExpectedSessionVersion: 1, ExpectedFileVersion: 0},
			&pb.CancelUploadResponse{},
		},
		{
			"file status scope",
			pb.FileUploadService_GetFileStatus_FullMethodName,
			&pb.GetFileStatusRequest{FileId: id},
			&pb.GetFileStatusResponse{},
		},
		{
			"bind CAS",
			pb.FileBindingService_BindFile_FullMethodName,
			&pb.BindFileRequest{FileId: id, OperationId: id, ExpectedFileVersion: 0, ResourceType: "application", ResourceId: id},
			&pb.BindFileResponse{},
		},
		{
			"release CAS",
			pb.FileBindingService_ReleaseBinding_FullMethodName,
			&pb.ReleaseBindingRequest{FileId: id, BindingId: id, OperationId: id, ExpectedFileVersion: 1},
			&pb.ReleaseBindingResponse{},
		},
		{
			"download scope",
			pb.FileBindingService_GetDownloadURL_FullMethodName,
			&pb.GetDownloadURLRequest{FileId: id},
			&pb.GetDownloadURLResponse{},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newRPCFixture(t, nil, nil)
			ctx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("x-principal-sub", f.actor.String()))
			err := f.conn.Invoke(ctx, tc.method, tc.request, tc.response)
			if status.Code(err) != codes.InvalidArgument {
				t.Fatalf("error = %v", err)
			}
			if len(f.stub.calls) != 0 {
				t.Fatal("invalid request reached service")
			}
			found := false
			for _, detail := range status.Convert(err).Details() {
				if v, ok := detail.(*errdetails.BadRequest); ok && len(v.FieldViolations) > 0 {
					found = true
				}
			}
			if !found {
				t.Fatal("validation field violations were lost")
			}
		})
	}
}

func TestRPCApplicationErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		kind apperr.Kind
		code codes.Code
	}{
		{"invalid", apperr.InvalidArgument, codes.InvalidArgument}, {"unauthorized", apperr.Unauthorized, codes.Unauthenticated},
		{"forbidden", apperr.Forbidden, codes.PermissionDenied}, {"missing", apperr.NotFound, codes.NotFound},
		{"duplicate", apperr.AlreadyExists, codes.AlreadyExists}, {"CAS", apperr.Aborted, codes.Aborted},
		{"invalid state", apperr.FailedPrecondition, codes.FailedPrecondition}, {"dependency", apperr.Unavailable, codes.Unavailable},
		{"internal", apperr.Internal, codes.Internal}, {"canceled", apperr.Canceled, codes.Canceled}, {"deadline", apperr.DeadlineExceeded, codes.DeadlineExceeded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newRPCFixture(
				t,
				func(s *businessStub) {
					s.resultError = fmt.Errorf("private operation: %w", apperr.New(tc.kind, "file_test_reason", "public message", errors.New("private storage detail")))
				},
				nil,
			)
			ctx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("x-principal-sub", f.actor.String()))
			_, err := pb.NewFileUploadServiceClient(f.conn).GetUpload(ctx, &pb.GetUploadRequest{UploadSessionId: f.session.Id})
			message := "public message"
			if tc.code == codes.Internal {
				message = "internal server error"
			}
			if tc.code == codes.Unavailable {
				message = "service unavailable"
			}
			if status.Code(err) != tc.code || status.Convert(err).Message() != message {
				t.Fatalf("error = %v", err)
			}
			if strings.Contains(err.Error(), "private") {
				t.Fatal("private cause leaked")
			}
			found := false
			for _, detail := range status.Convert(err).Details() {
				if info, ok := detail.(*errdetails.ErrorInfo); ok && info.Reason == "file_test_reason" && info.Domain == "careeria.file" {
					found = true
				}
			}
			if !found {
				t.Fatal("application error reason was lost")
			}
		})
	}
}

func TestRPCRecovery(t *testing.T) {
	for _, tc := range []struct {
		name         string
		panic        bool
		nilResponse  bool
		unknownState bool
	}{
		{name: "panic", panic: true}, {name: "unexpected error"}, {name: "missing result", nilResponse: true}, {name: "invalid resource state", unknownState: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newRPCFixture(t, func(s *businessStub) {
				switch {
				case tc.panic:
					s.handle = func(context.Context) error { panic("private panic detail") }
				case tc.nilResponse:
					s.upload.File = nil
				case tc.unknownState:
					s.upload.File.State = "private-unknown-state"
				default:
					s.resultError = errors.New("private storage error")
				}
			}, nil)
			ctx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("x-principal-sub", f.actor.String()))
			_, err := pb.NewFileUploadServiceClient(f.conn).GetUpload(ctx, &pb.GetUploadRequest{UploadSessionId: f.session.Id})
			if status.Code(err) != codes.Internal || strings.Contains(err.Error(), "private") {
				t.Fatalf("error = %v", err)
			}
		})
	}
}

type methodTimeout struct{ value time.Duration }

func (t methodTimeout) Timeout(string) time.Duration { return t.value }

func TestRPCMethodTimeout(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value time.Duration
		want  codes.Code
	}{{"deadline propagated", 20 * time.Millisecond, codes.DeadlineExceeded}, {"disabled", 0, codes.OK}} {
		t.Run(tc.name, func(t *testing.T) {
			observed := make(chan bool, 1)
			f := newRPCFixture(
				t,
				func(s *businessStub) {
					s.handle = func(ctx context.Context) error {
						_, ok := ctx.Deadline()
						observed <- ok
						if tc.value > 0 {
							<-ctx.Done()
							return ctx.Err()
						}
						return nil
					}
				},
				&interceptor.MethodTimeoutConfig{Provider: methodTimeout{tc.value}},
			)
			ctx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("x-principal-sub", f.actor.String()))
			_, err := pb.NewFileUploadServiceClient(f.conn).GetUpload(ctx, &pb.GetUploadRequest{UploadSessionId: f.session.Id})
			if status.Code(err) != tc.want {
				t.Fatalf("error = %v", err)
			}
			if <-observed != (tc.value > 0) {
				t.Fatal("method deadline was not propagated")
			}
		})
	}
}

func TestRPCRequestMetadata(t *testing.T) {
	for _, tc := range []struct {
		name          string
		requestID     string
		correlationID string
	}{{name: "generated"}, {name: "forwarded", requestID: "request-123", correlationID: "correlation-456"}} {
		t.Run(tc.name, func(t *testing.T) {
			f := newRPCFixture(t, nil, nil)
			md := metadata.Pairs("x-principal-sub", f.actor.String())
			if tc.requestID != "" {
				md.Set("x-request-id", tc.requestID)
				md.Set("x-correlation-id", tc.correlationID)
			}
			ctx := metadata.NewOutgoingContext(t.Context(), md)
			var headers metadata.MD
			_, err := pb.NewFileUploadServiceClient(f.conn).GetUpload(ctx, &pb.GetUploadRequest{UploadSessionId: f.session.Id}, grpc.Header(&headers))
			if err != nil {
				t.Fatal(err)
			}
			call := <-f.stub.calls
			if call.RequestID == "" || call.CorrelationID == "" || len(headers.Get("x-request-id")) != 1 || headers.Get("x-request-id")[0] != call.RequestID {
				t.Fatalf("request metadata = %#v, headers = %v", call, headers)
			}
			if tc.requestID != "" && (call.RequestID != tc.requestID || call.CorrelationID != tc.correlationID) {
				t.Fatal("forwarded IDs were replaced")
			}
			if tc.requestID == "" && call.CorrelationID != call.RequestID {
				t.Fatal("default correlation ID differs from request ID")
			}
		})
	}
}

func TestRPCMetrics(t *testing.T) {
	for _, tc := range []struct {
		name    string
		invalid bool
		code    string
	}{{"success", false, "OK"}, {"validation failure", true, "InvalidArgument"}} {
		t.Run(tc.name, func(t *testing.T) {
			f := newRPCFixture(t, nil, nil)
			id := f.session.Id
			if tc.invalid {
				id = "invalid"
			}
			ctx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("x-principal-sub", f.actor.String()))
			_, _ = pb.NewFileUploadServiceClient(f.conn).GetUpload(ctx, &pb.GetUploadRequest{UploadSessionId: id})
			families, err := f.registry.Gather()
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, family := range families {
				if family.GetName() != "file_test_grpc_requests_handled_total" {
					continue
				}
				for _, metric := range family.Metric {
					labels := map[string]string{}
					for _, label := range metric.Label {
						labels[label.GetName()] = label.GetValue()
					}
					if labels["method"] == "GetUpload" && labels["code"] == tc.code && metric.GetCounter().GetValue() == 1 {
						found = true
					}
				}
			}
			if !found {
				t.Fatal("RPC result was not counted")
			}
		})
	}
}
