package rpcclient

import (
	"context"
	"testing"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	interceptor "github.com/krackl1n/careeria/grpc/client/interceptor"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestFileRetry(t *testing.T) {
	for _, tc := range []struct {
		name      string
		method    string
		code      codes.Code
		recover   bool
		wantCalls int
	}{
		{name: "bind recovers after lost response", method: pb.FileBindingService_BindFile_FullMethodName, code: codes.Unavailable, recover: true, wantCalls: 2},
		{name: "inspect recovers", method: pb.FileBindingService_InspectFileForBinding_FullMethodName, code: codes.Unavailable, recover: true, wantCalls: 2},
		{name: "release recovers", method: pb.FileBindingService_ReleaseBinding_FullMethodName, code: codes.Unavailable, recover: true, wantCalls: 2},
		{name: "outage is bounded", method: pb.FileBindingService_BindFile_FullMethodName, code: codes.Unavailable, wantCalls: 3},
		{name: "denial is final", method: pb.FileBindingService_BindFile_FullMethodName, code: codes.PermissionDenied, wantCalls: 1},
		{name: "CAS handled by binding adapter", method: pb.FileBindingService_BindFile_FullMethodName, code: codes.Aborted, wantCalls: 1},
		{name: "deadline not retried", method: pb.FileBindingService_BindFile_FullMethodName, code: codes.DeadlineExceeded, wantCalls: 1},
		{name: "unknown method not retried", method: "/other/Command", code: codes.Unavailable, wantCalls: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			request := &pb.BindFileRequest{OperationId: "stable-operation", FileId: "stable-file", ExpectedFileVersion: 7}
			invoke := func(_ context.Context, _ string, received, reply any, _ *grpc.ClientConn, _ ...grpc.CallOption) error {
				calls++
				if received != request || request.OperationId != "stable-operation" || request.ExpectedFileVersion != 7 {
					t.Fatal("retry changed idempotency attributes")
				}
				if tc.recover && calls > 1 {
					return nil
				}
				return status.Error(tc.code, "transport failed")
			}
			err := interceptor.UnaryRetry(FileRetry(3, 0))(t.Context(), tc.method, request, &pb.BindFileResponse{}, nil, invoke)
			if calls != tc.wantCalls || (err == nil) != tc.recover {
				t.Fatalf("calls=%d, error=%v", calls, err)
			}
		})
	}
}
