package grpc

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	"github.com/krackl1n/careeria/services/file/internal/domain/content"
	"github.com/krackl1n/careeria/services/file/internal/usecase/apperr"
)

func TestBeginUpload(t *testing.T) {
	for _, tc := range []struct {
		name    string
		fail    bool
		noFirst bool
	}{{"request and response", false, false}, {"service failure", true, false}, {"replayed terminal upload", false, true}} {
		t.Run(tc.name, func(t *testing.T) {
			f := newRPCFixture(t, func(stub *businessStub) {
				if tc.noFirst {
					stub.first = nil
				}
				if tc.fail {
					stub.resultError = fmt.Errorf("service detail: %w", apperr.New(apperr.Forbidden, "file_access_denied", "access denied", errors.New("private cause")))
				}
			}, nil)
			request := &pb.BeginUploadRequest{
				OperationId:       f.operationID.String(),
				OwnerIdentityId:   f.ownerID.String(),
				Purpose:           "resume",
				DeclaredFilename:  "Резюме.pdf",
				ResourceType:      "resume_version",
				ResourceId:        f.resourceID.String(),
				DeclaredMimeType:  proto.String("application/pdf"),
				DeclaredSizeBytes: proto.Int64(42),
				DeclaredSha256:    proto.String(strings.Repeat("a", 64)),
			}
			response := &pb.BeginUploadResponse{}
			ctx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("x-principal-sub", f.actor.String()))
			err := f.conn.Invoke(ctx, pb.FileUploadService_BeginUpload_FullMethodName, request, response)
			if tc.fail {
				if status.Code(err) != codes.PermissionDenied || strings.Contains(err.Error(), "private") {
					t.Fatalf("error = %v", err)
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}
				want := &pb.BeginUploadResponse{Upload: f.observation, FirstPart: f.part}
				if tc.noFirst {
					want.FirstPart = nil
				}
				if !proto.Equal(response, want) {
					t.Fatalf("response = %v, want %v", response, want)
				}
			}
			call := <-f.stub.calls
			if call.Method != "BeginUpload" || call.Caller.IdentityID != f.actor || call.Caller.Service != "candidate" {
				t.Fatalf("call = %#v", call)
			}
			if !reflect.DeepEqual(
				call.Attributes,
				[]any{
					f.operationID,
					f.ownerID,
					"resume",
					"Резюме.pdf",
					"resume_version",
					f.resourceID,
					content.Declaration{MIMEType: "application/pdf", SizeBytes: proto.Int64(42), SHA256: strings.Repeat("a", 64)},
				},
			) {
				t.Fatalf("attributes = %#v", call.Attributes)
			}
		})
	}
}

func TestGetUpload(t *testing.T) {
	for _, tc := range []struct {
		name string
		fail bool
	}{{"request and response", false}, {"service failure", true}} {
		t.Run(tc.name, func(t *testing.T) {
			f := newRPCFixture(t, func(stub *businessStub) {
				if tc.fail {
					stub.resultError = fmt.Errorf("service detail: %w", apperr.New(apperr.Forbidden, "file_access_denied", "access denied", errors.New("private cause")))
				}
			}, nil)
			request := &pb.GetUploadRequest{UploadSessionId: f.stub.upload.Session.ID.String()}
			response := &pb.GetUploadResponse{}
			ctx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("x-principal-sub", f.actor.String()))
			err := f.conn.Invoke(ctx, pb.FileUploadService_GetUpload_FullMethodName, request, response)
			if tc.fail {
				if status.Code(err) != codes.PermissionDenied || strings.Contains(err.Error(), "private") {
					t.Fatalf("error = %v", err)
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}
				want := &pb.GetUploadResponse{Upload: f.observation}
				if !proto.Equal(response, want) {
					t.Fatalf("response = %v, want %v", response, want)
				}
			}
			call := <-f.stub.calls
			if call.Method != "GetUpload" || call.Caller.IdentityID != f.actor || call.Caller.Service != "candidate" {
				t.Fatalf("call = %#v", call)
			}
			if !reflect.DeepEqual(call.Attributes, []any{f.stub.upload.Session.ID}) {
				t.Fatalf("attributes = %#v", call.Attributes)
			}
		})
	}
}

func TestGetUploadOperation(t *testing.T) {
	for _, tc := range []struct {
		name string
		fail bool
	}{{"request and response", false}, {"service failure", true}} {
		t.Run(tc.name, func(t *testing.T) {
			f := newRPCFixture(t, func(stub *businessStub) {
				if tc.fail {
					stub.resultError = fmt.Errorf("service detail: %w", apperr.New(apperr.Forbidden, "file_access_denied", "access denied", errors.New("private cause")))
				}
			}, nil)
			request := &pb.GetUploadOperationRequest{OperationId: f.operationID.String()}
			response := &pb.GetUploadOperationResponse{}
			ctx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("x-principal-sub", f.actor.String()))
			err := f.conn.Invoke(ctx, pb.FileUploadService_GetUploadOperation_FullMethodName, request, response)
			if tc.fail {
				if status.Code(err) != codes.PermissionDenied || strings.Contains(err.Error(), "private") {
					t.Fatalf("error = %v", err)
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}
				want := &pb.GetUploadOperationResponse{Upload: f.observation}
				if !proto.Equal(response, want) {
					t.Fatalf("response = %v, want %v", response, want)
				}
			}
			call := <-f.stub.calls
			if call.Method != "GetUploadOperation" || call.Caller.IdentityID != f.actor || call.Caller.Service != "candidate" {
				t.Fatalf("call = %#v", call)
			}
			if !reflect.DeepEqual(call.Attributes, []any{f.operationID}) {
				t.Fatalf("attributes = %#v", call.Attributes)
			}
		})
	}
}

func TestRenewUploadURL(t *testing.T) {
	for _, tc := range []struct {
		name string
		fail bool
	}{{"request and response", false}, {"service failure", true}} {
		t.Run(tc.name, func(t *testing.T) {
			f := newRPCFixture(t, func(stub *businessStub) {
				if tc.fail {
					stub.resultError = fmt.Errorf("service detail: %w", apperr.New(apperr.Forbidden, "file_access_denied", "access denied", errors.New("private cause")))
				}
			}, nil)
			request := &pb.RenewUploadURLRequest{
				UploadSessionId:        f.stub.upload.Session.ID.String(),
				PartNumber:             int32(3),
				ExpectedSessionVersion: int64(21),
				ExpectedFileVersion:    int64(34),
			}
			response := &pb.RenewUploadURLResponse{}
			ctx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("x-principal-sub", f.actor.String()))
			err := f.conn.Invoke(ctx, pb.FileUploadService_RenewUploadURL_FullMethodName, request, response)
			if tc.fail {
				if status.Code(err) != codes.PermissionDenied || strings.Contains(err.Error(), "private") {
					t.Fatalf("error = %v", err)
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}
				want := &pb.RenewUploadURLResponse{
					Upload: f.observation,
					Part:   &pb.FileUploadPartURL{PartNumber: 3, Url: f.part.Url, Method: f.part.Method, ExpiresAt: f.part.ExpiresAt},
				}
				if !proto.Equal(response, want) {
					t.Fatalf("response = %v, want %v", response, want)
				}
			}
			call := <-f.stub.calls
			if call.Method != "RenewUploadURL" || call.Caller.IdentityID != f.actor || call.Caller.Service != "candidate" {
				t.Fatalf("call = %#v", call)
			}
			if !reflect.DeepEqual(call.Attributes, []any{f.stub.upload.Session.ID, int32(3), int64(21), int64(34)}) {
				t.Fatalf("attributes = %#v", call.Attributes)
			}
		})
	}
}

func TestCompleteUpload(t *testing.T) {
	for _, tc := range []struct {
		name string
		fail bool
	}{{"request and response", false}, {"service failure", true}} {
		t.Run(tc.name, func(t *testing.T) {
			f := newRPCFixture(t, func(stub *businessStub) {
				if tc.fail {
					stub.resultError = fmt.Errorf("service detail: %w", apperr.New(apperr.Forbidden, "file_access_denied", "access denied", errors.New("private cause")))
				}
			}, nil)
			request := &pb.CompleteUploadRequest{UploadSessionId: f.stub.upload.Session.ID.String(), ExpectedSessionVersion: int64(21), ExpectedFileVersion: int64(34)}
			response := &pb.CompleteUploadResponse{}
			ctx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("x-principal-sub", f.actor.String()))
			err := f.conn.Invoke(ctx, pb.FileUploadService_CompleteUpload_FullMethodName, request, response)
			if tc.fail {
				if status.Code(err) != codes.PermissionDenied || strings.Contains(err.Error(), "private") {
					t.Fatalf("error = %v", err)
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}
				want := &pb.CompleteUploadResponse{Upload: f.observation}
				if !proto.Equal(response, want) {
					t.Fatalf("response = %v, want %v", response, want)
				}
			}
			call := <-f.stub.calls
			if call.Method != "CompleteUpload" || call.Caller.IdentityID != f.actor || call.Caller.Service != "candidate" {
				t.Fatalf("call = %#v", call)
			}
			if !reflect.DeepEqual(call.Attributes, []any{f.stub.upload.Session.ID, int64(21), int64(34)}) {
				t.Fatalf("attributes = %#v", call.Attributes)
			}
		})
	}
}

func TestCancelUpload(t *testing.T) {
	for _, tc := range []struct {
		name string
		fail bool
	}{{"request and response", false}, {"service failure", true}} {
		t.Run(tc.name, func(t *testing.T) {
			f := newRPCFixture(t, func(stub *businessStub) {
				if tc.fail {
					stub.resultError = fmt.Errorf("service detail: %w", apperr.New(apperr.Forbidden, "file_access_denied", "access denied", errors.New("private cause")))
				}
			}, nil)
			request := &pb.CancelUploadRequest{UploadSessionId: f.stub.upload.Session.ID.String(), ExpectedSessionVersion: int64(21), ExpectedFileVersion: int64(34)}
			response := &pb.CancelUploadResponse{}
			ctx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("x-principal-sub", f.actor.String()))
			err := f.conn.Invoke(ctx, pb.FileUploadService_CancelUpload_FullMethodName, request, response)
			if tc.fail {
				if status.Code(err) != codes.PermissionDenied || strings.Contains(err.Error(), "private") {
					t.Fatalf("error = %v", err)
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}
				want := &pb.CancelUploadResponse{Upload: f.observation}
				if !proto.Equal(response, want) {
					t.Fatalf("response = %v, want %v", response, want)
				}
			}
			call := <-f.stub.calls
			if call.Method != "CancelUpload" || call.Caller.IdentityID != f.actor || call.Caller.Service != "candidate" {
				t.Fatalf("call = %#v", call)
			}
			if !reflect.DeepEqual(call.Attributes, []any{f.stub.upload.Session.ID, int64(21), int64(34)}) {
				t.Fatalf("attributes = %#v", call.Attributes)
			}
		})
	}
}

func TestGetFileStatus(t *testing.T) {
	for _, tc := range []struct {
		name string
		fail bool
	}{{"request and response", false}, {"service failure", true}} {
		t.Run(tc.name, func(t *testing.T) {
			f := newRPCFixture(t, func(stub *businessStub) {
				if tc.fail {
					stub.resultError = fmt.Errorf("service detail: %w", apperr.New(apperr.Forbidden, "file_access_denied", "access denied", errors.New("private cause")))
				}
			}, nil)
			request := &pb.GetFileStatusRequest{FileId: f.stub.upload.File.ID.String(), BindingId: f.stub.upload.Binding.ID.String()}
			response := &pb.GetFileStatusResponse{}
			ctx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("x-principal-sub", f.actor.String()))
			err := f.conn.Invoke(ctx, pb.FileUploadService_GetFileStatus_FullMethodName, request, response)
			if tc.fail {
				if status.Code(err) != codes.PermissionDenied || strings.Contains(err.Error(), "private") {
					t.Fatalf("error = %v", err)
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}
				want := &pb.GetFileStatusResponse{File: f.file}
				if !proto.Equal(response, want) {
					t.Fatalf("response = %v, want %v", response, want)
				}
			}
			call := <-f.stub.calls
			if call.Method != "GetFileStatus" || call.Caller.IdentityID != f.actor || call.Caller.Service != "candidate" {
				t.Fatalf("call = %#v", call)
			}
			if !reflect.DeepEqual(call.Attributes, []any{f.stub.upload.File.ID, f.stub.upload.Binding.ID}) {
				t.Fatalf("attributes = %#v", call.Attributes)
			}
		})
	}
}

func TestBindFile(t *testing.T) {
	for _, tc := range []struct {
		name string
		fail bool
	}{{"request and response", false}, {"service failure", true}} {
		t.Run(tc.name, func(t *testing.T) {
			f := newRPCFixture(t, func(stub *businessStub) {
				if tc.fail {
					stub.resultError = fmt.Errorf("service detail: %w", apperr.New(apperr.Forbidden, "file_access_denied", "access denied", errors.New("private cause")))
				}
			}, nil)
			request := &pb.BindFileRequest{
				FileId:              f.stub.upload.File.ID.String(),
				OperationId:         f.operationID.String(),
				ExpectedFileVersion: int64(34),
				ResourceType:        "resume_version",
				ResourceId:          f.resourceID.String(),
			}
			response := &pb.BindFileResponse{}
			ctx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("x-principal-sub", f.actor.String()))
			err := f.conn.Invoke(ctx, pb.FileBindingService_BindFile_FullMethodName, request, response)
			if tc.fail {
				if status.Code(err) != codes.PermissionDenied || strings.Contains(err.Error(), "private") {
					t.Fatalf("error = %v", err)
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}
				want := &pb.BindFileResponse{Binding: f.binding, FileVersion: 11}
				if !proto.Equal(response, want) {
					t.Fatalf("response = %v, want %v", response, want)
				}
			}
			call := <-f.stub.calls
			if call.Method != "BindFile" || call.Caller.IdentityID != f.actor || call.Caller.Service != "candidate" {
				t.Fatalf("call = %#v", call)
			}
			if !reflect.DeepEqual(call.Attributes, []any{f.stub.upload.File.ID, f.operationID, int64(34), "resume_version", f.resourceID}) {
				t.Fatalf("attributes = %#v", call.Attributes)
			}
		})
	}
}

func TestReleaseBinding(t *testing.T) {
	for _, tc := range []struct {
		name string
		fail bool
	}{{"request and response", false}, {"service failure", true}} {
		t.Run(tc.name, func(t *testing.T) {
			f := newRPCFixture(t, func(stub *businessStub) {
				if tc.fail {
					stub.resultError = fmt.Errorf("service detail: %w", apperr.New(apperr.Forbidden, "file_access_denied", "access denied", errors.New("private cause")))
				}
			}, nil)
			request := &pb.ReleaseBindingRequest{
				FileId:                 f.stub.upload.File.ID.String(),
				BindingId:              f.stub.upload.Binding.ID.String(),
				OperationId:            f.operationID.String(),
				ExpectedFileVersion:    int64(34),
				ExpectedBindingVersion: int64(55),
			}
			response := &pb.ReleaseBindingResponse{}
			ctx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("x-principal-sub", f.actor.String()))
			err := f.conn.Invoke(ctx, pb.FileBindingService_ReleaseBinding_FullMethodName, request, response)
			if tc.fail {
				if status.Code(err) != codes.PermissionDenied || strings.Contains(err.Error(), "private") {
					t.Fatalf("error = %v", err)
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}
				want := &pb.ReleaseBindingResponse{Binding: f.binding, FileVersion: 11}
				if !proto.Equal(response, want) {
					t.Fatalf("response = %v, want %v", response, want)
				}
			}
			call := <-f.stub.calls
			if call.Method != "ReleaseBinding" || call.Caller.IdentityID != f.actor || call.Caller.Service != "candidate" {
				t.Fatalf("call = %#v", call)
			}
			if !reflect.DeepEqual(call.Attributes, []any{f.stub.upload.File.ID, f.stub.upload.Binding.ID, f.operationID, int64(34), int64(55)}) {
				t.Fatalf("attributes = %#v", call.Attributes)
			}
		})
	}
}

func TestGetDownloadURL(t *testing.T) {
	for _, tc := range []struct {
		name string
		fail bool
	}{{"request and response", false}, {"service failure", true}} {
		t.Run(tc.name, func(t *testing.T) {
			f := newRPCFixture(t, func(stub *businessStub) {
				if tc.fail {
					stub.resultError = fmt.Errorf("service detail: %w", apperr.New(apperr.Forbidden, "file_access_denied", "access denied", errors.New("private cause")))
				}
			}, nil)
			request := &pb.GetDownloadURLRequest{FileId: f.stub.upload.File.ID.String(), BindingId: f.stub.upload.Binding.ID.String()}
			response := &pb.GetDownloadURLResponse{}
			ctx := metadata.NewOutgoingContext(t.Context(), metadata.Pairs("x-principal-sub", f.actor.String()))
			err := f.conn.Invoke(ctx, pb.FileBindingService_GetDownloadURL_FullMethodName, request, response)
			if tc.fail {
				if status.Code(err) != codes.PermissionDenied || strings.Contains(err.Error(), "private") {
					t.Fatalf("error = %v", err)
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}
				want := &pb.GetDownloadURLResponse{Url: f.part.Url, ExpiresAt: f.part.ExpiresAt}
				if !proto.Equal(response, want) {
					t.Fatalf("response = %v, want %v", response, want)
				}
			}
			call := <-f.stub.calls
			if call.Method != "GetDownloadURL" || call.Caller.IdentityID != f.actor || call.Caller.Service != "candidate" {
				t.Fatalf("call = %#v", call)
			}
			if !reflect.DeepEqual(call.Attributes, []any{f.stub.upload.File.ID, f.stub.upload.Binding.ID}) {
				t.Fatalf("attributes = %#v", call.Attributes)
			}
		})
	}
}
